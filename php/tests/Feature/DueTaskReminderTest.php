<?php

use App\Models\Project;
use App\Models\Task;
use App\Models\User;
use App\Notifications\DueTasksReminder;
use Illuminate\Console\Scheduling\Event;
use Illuminate\Console\Scheduling\Schedule;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Notifications\ChannelManager;
use Illuminate\Notifications\SendQueuedNotifications;
use Illuminate\Support\Facades\Notification;
use Illuminate\Support\Facades\Queue;

uses(RefreshDatabase::class);

/**
 * Create a task in the project, assigned to the user (null for nobody), due the given minutes from now.
 *
 * @param  array<string, mixed>  $attributes
 */
function dueTask(Project $project, ?User $assignee, int $minutes, string $title, array $attributes = []): Task
{
    return Task::factory()->for($project)->create([
        'title' => $title,
        'due_at' => now()->addMinutes($minutes),
        'assignee_id' => $assignee?->id,
        ...$attributes,
    ]);
}

test('the reminder lists only open tasks due within 24 hours', function () {
    $this->travelTo('2026-12-24 08:00:00');
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);
    Notification::fake();

    $soon = dueTask($project, $member, 2 * 60, 'Due in two hours');
    $doing = dueTask($project, $member, 24 * 60, 'Due in exactly a day', ['status' => 'doing']);
    dueTask($project, $member, 25 * 60, 'Due in 25 hours');
    dueTask($project, $member, -60, 'Already overdue');
    dueTask($project, $member, 60, 'Already done', ['status' => 'done']);
    dueTask($project, null, 60, "Nobody's task");
    dueTask($project, $member, 60, 'Without a due date', ['due_at' => null]);
    dueTask($project, $member, 60, 'In the trash')->delete();

    $this->artisan('tasks:remind-due')
        ->expectsOutput('Queued reminders to 1 assignees about 2 tasks.')
        ->assertSuccessful();

    Notification::assertSentTimes(DueTasksReminder::class, 1);
    Notification::assertSentTo(
        $member,
        DueTasksReminder::class,
        fn (DueTasksReminder $notification) => $notification->tasks->pluck('id')->all() === [$soon->id, $doing->id],
    );
});

test('each assignee gets one reminder with all their tasks', function () {
    $this->travelTo('2026-12-24 08:00:00');
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $other = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);
    Notification::fake();

    $ownerFirst = dueTask($project, $owner, 60, "Owner's first");
    $ownerElsewhere = dueTask($other, $owner, 3 * 60, "Owner's in another project");
    $ownerLast = dueTask($project, $owner, 5 * 60, "Owner's last");
    $memberOnly = dueTask($project, $member, 2 * 60, "Member's only");

    $this->artisan('tasks:remind-due')->assertSuccessful();

    Notification::assertSentTimes(DueTasksReminder::class, 2);
    Notification::assertSentTo(
        $owner,
        DueTasksReminder::class,
        fn (DueTasksReminder $notification) => $notification->tasks->pluck('id')->all() === [$ownerFirst->id, $ownerElsewhere->id, $ownerLast->id],
    );
    Notification::assertSentTo(
        $member,
        DueTasksReminder::class,
        fn (DueTasksReminder $notification) => $notification->tasks->pluck('id')->all() === [$memberOnly->id],
    );
});

test('a task is reminded on the morning before it is due', function () {
    $this->travelTo('2026-12-23 08:00:00');
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    // Due dates from the form are stored as the end of the day (UTC).
    $task = dueTask($project, $owner, 0, 'Ship it', ['due_at' => '2026-12-24 23:59:59']);
    Notification::fake();

    $this->artisan('tasks:remind-due')->assertSuccessful();
    Notification::assertNothingSent();

    $this->travel(1)->day();
    $this->artisan('tasks:remind-due')->assertSuccessful();
    Notification::assertSentTo(
        $owner,
        DueTasksReminder::class,
        fn (DueTasksReminder $notification) => $notification->tasks->pluck('id')->all() === [$task->id],
    );

    $this->travel(1)->day();
    $this->artisan('tasks:remind-due')->assertSuccessful();
    Notification::assertSentTimes(DueTasksReminder::class, 1);
});

test('the reminder email links each task', function () {
    $this->travelTo('2026-12-24 08:00:00');
    $owner = User::factory()->create(['name' => 'Taylor']);
    $project = Project::factory()->for($owner, 'owner')->create(['name' => 'Launch']);
    $task = dueTask($project, $owner, 60, 'Ship R&D\'s fix', ['due_at' => '2026-12-24 23:59:59']);

    // Without fakes, the sync queue and the array mailer (phpunit.xml) deliver the email.
    $this->artisan('tasks:remind-due')->assertSuccessful();

    $email = deliveredEmails()->sole();
    $body = quoted_printable_decode($email->toString());

    expect($email->getEnvelope()->getRecipients()[0]->getAddress())->toBe($owner->email)
        ->and($body)->toContain('Subject: Tasks due within 24 hours')
        ->toContain('Hi Taylor')
        ->toContain('Ship R&amp;D\'s fix</a>')
        ->not->toContain('&amp;amp;')
        ->toContain('Launch, due 2026-12-24')
        ->toContain(route('projects.tasks.show', [$project, $task]));
});

test('a reminder whose tasks were all deleted in the queue is not sent', function () {
    $this->travelTo('2026-12-24 08:00:00');
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    dueTask($project, $owner, 60, 'Ship it');
    Queue::fake();

    $this->artisan('tasks:remind-due')->assertSuccessful();

    $job = Queue::pushed(SendQueuedNotifications::class)->sole();
    $project->delete();

    // Unserializing restores the tasks from the database, as the worker does.
    unserialize(serialize($job))->handle(app(ChannelManager::class));

    expect(deliveredEmails())->toBeEmpty();
});

test('the reminder is scheduled every morning on one server', function () {
    /** @var Event $event */
    $event = collect(app(Schedule::class)->events())
        ->sole(fn (Event $event) => str_contains((string) $event->command, 'tasks:remind-due'));

    expect($event->expression)->toBe('0 8 * * *')
        ->and($event->onOneServer)->toBeTrue();
});
