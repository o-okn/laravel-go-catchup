<?php

use App\Events\TaskAssigned;
use App\Listeners\SendTaskAssignedNotification;
use App\Models\Project;
use App\Models\Task;
use App\Models\User;
use App\Notifications\TaskAssigned as TaskAssignedNotification;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Mail\SentMessage;
use Illuminate\Notifications\ChannelManager;
use Illuminate\Notifications\SendQueuedNotifications;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\Event;
use Illuminate\Support\Facades\Mail;
use Illuminate\Support\Facades\Notification;
use Illuminate\Support\Facades\Queue;

uses(RefreshDatabase::class);

/**
 * The emails the array mailer (phpunit.xml) has delivered so far.
 *
 * @return Collection<int, SentMessage>
 */
function deliveredEmails(): Collection
{
    return Mail::mailer()->getSymfonyTransport()->messages();
}

test('the listener for task assignment is registered', function () {
    Event::fake();

    Event::assertListening(TaskAssigned::class, SendTaskAssignedNotification::class);
});

test('creating an assigned task notifies the assignee through the queue', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);
    Queue::fake();

    $this->actingAs($owner)->post(route('projects.tasks.store', $project), [
        'title' => 'Write the release notes',
        'priority' => '2',
        'assignee_id' => $member->id,
    ])->assertRedirect();

    $task = Task::where('title', 'Write the release notes')->sole();

    Queue::assertPushed(SendQueuedNotifications::class, 1);
    Queue::assertPushed(
        SendQueuedNotifications::class,
        fn (SendQueuedNotifications $job) => $job->notification instanceof TaskAssignedNotification
            && $job->notification->task->is($task)
            && $job->notifiables->sole()->is($member),
    );
});

test('creating an unassigned task notifies nobody', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    Notification::fake();

    $this->actingAs($owner)->post(route('projects.tasks.store', $project), [
        'title' => 'Nobody\'s yet',
        'priority' => '2',
    ])->assertRedirect();

    Notification::assertNothingSent();
});

test('changing the assignee notifies the new assignee', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);
    $task = Task::factory()->for($project)->for($owner, 'creator')->create(['assignee_id' => $owner->id]);
    Notification::fake();

    $this->actingAs($owner)
        ->patch(route('projects.tasks.update', [$project, $task]), ['assignee_id' => $member->id])
        ->assertRedirect(route('projects.tasks.show', [$project, $task]));

    Notification::assertSentTimes(TaskAssignedNotification::class, 1);
    Notification::assertSentTo($member, TaskAssignedNotification::class, fn (TaskAssignedNotification $notification) => $notification->task->is($task));
});

test('updates that keep or clear the assignee notify nobody', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $task = Task::factory()->for($project)->for($owner, 'creator')->create(['assignee_id' => $owner->id]);
    Notification::fake();

    foreach ([
        ['status' => 'doing'],
        ['title' => 'Renamed', 'priority' => '3', 'assignee_id' => (string) $owner->id],
        ['assignee_id' => ''],
    ] as $form) {
        $this->actingAs($owner)
            ->patch(route('projects.tasks.update', [$project, $task]), $form)
            ->assertRedirect(route('projects.tasks.show', [$project, $task]));
    }

    expect($task->fresh())->title->toBe('Renamed')->assignee_id->toBeNull();
    Notification::assertNothingSent();
});

test('the notification emails the assignee a link to the task', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create(['name' => 'Launch']);
    $member = User::factory()->create();
    addMember($project, $member);

    // Without fakes, phpunit.xml runs the queue synchronously and keeps mail in the array mailer.
    $this->actingAs($owner)->post(route('projects.tasks.store', $project), [
        'title' => 'Ship R&D\'s fix',
        'priority' => '2',
        'due_at' => '2026-12-24',
        'assignee_id' => $member->id,
    ])->assertRedirect();

    $task = Task::where('title', 'Ship R&D\'s fix')->sole();
    $email = deliveredEmails()->sole();
    $body = quoted_printable_decode($email->toString());

    expect($email->getEnvelope()->getRecipients())->toHaveCount(1)
        ->and($email->getEnvelope()->getRecipients()[0]->getAddress())->toBe($member->email)
        ->and($body)->toContain('Subject: You were assigned: Ship R&D\'s fix')
        ->toContain('**Ship R&D\'s fix**')
        ->toContain('Ship R&amp;D\'s fix</strong>')
        ->not->toContain('&amp;amp;')
        ->not->toContain('&#039;')
        ->toContain('Launch')
        ->toContain('Due 2026-12-24')
        ->toContain(route('projects.tasks.show', [$project, $task]));
});

test('the queued notification is sent only while the task is still assigned to the same user', function (string $change, int $expected) {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);
    Queue::fake();

    $this->actingAs($owner)->post(route('projects.tasks.store', $project), [
        'title' => 'Ship it',
        'priority' => '2',
        'assignee_id' => $member->id,
    ])->assertRedirect();

    $task = Task::where('title', 'Ship it')->sole();
    match ($change) {
        'reassigned' => $task->update(['assignee_id' => $owner->id]),
        'trashed' => $task->delete(),
        default => null,
    };

    // A worker unserializes the job, which reloads the task from the database (SerializesModels).
    $job = unserialize(serialize(Queue::pushed(SendQueuedNotifications::class)->sole()));
    $job->handle(app(ChannelManager::class));

    expect(deliveredEmails())->toHaveCount($expected);
})->with([
    'reassigned' => ['reassigned', 0],
    'trashed' => ['trashed', 0],
    'still assigned' => ['unchanged', 1],
]);
