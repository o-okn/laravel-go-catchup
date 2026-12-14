<?php

use App\Enums\TaskStatus;
use App\Jobs\AggregateWeeklyReport;
use App\Jobs\DeliverWeeklyReports;
use App\Models\Project;
use App\Models\Task;
use App\Models\User;
use App\Models\WeeklyReport;
use App\Notifications\WeeklyReportReady;
use Carbon\CarbonImmutable;
use Illuminate\Bus\PendingBatch;
use Illuminate\Console\Scheduling\Event;
use Illuminate\Console\Scheduling\Schedule;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\Bus;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Facades\Notification;

uses(RefreshDatabase::class);

// The weekly report in these tests covers Monday 2026-12-07 to Monday
// 2026-12-14 (UTC), and runs at 08:00 on the 14th, as the schedule does.
beforeEach(function () {
    $this->since = CarbonImmutable::parse('2026-12-07 00:00:00');
    $this->until = CarbonImmutable::parse('2026-12-14 00:00:00');
    $this->travelTo($this->until->addHours(8));
});

test('the aggregate job counts the week for one project', function () {
    $owner = User::factory()->create(['name' => 'Olive']);
    $member = User::factory()->create(['name' => 'Max']);
    $project = Project::factory()->for($owner, 'owner')->create();
    addMember($project, $member);
    $other = Project::factory()->for($member, 'owner')->create();

    $completedAt = fn (CarbonImmutable $at) => ['status' => TaskStatus::Done, 'completed_at' => $at];
    Task::factory()->for($project)->create($completedAt($this->since));
    Task::factory()->for($project)->create($completedAt($this->until->subSecond()));
    Task::factory()->for($project)->create($completedAt($this->since->subSecond()));
    Task::factory()->for($project)->create($completedAt($this->until));
    Task::factory()->for($project)->create($completedAt($this->since->addHour()))->delete();

    Task::factory()->for($project)->create(['assignee_id' => $member->id, 'due_at' => $this->until->subDay()]);
    Task::factory()->for($project)->create(['assignee_id' => $member->id, 'due_at' => $this->until->addWeek()]);
    Task::factory()->for($project)->doing()->create(['assignee_id' => $owner->id, 'due_at' => null]);
    Task::factory()->for($project)->create(['due_at' => $this->until->subDays(2)]);
    Task::factory()->for($project)->create(['assignee_id' => $member->id, 'due_at' => $this->since, ...$completedAt($this->since->addHour())]);
    Task::factory()->for($other)->create(['assignee_id' => $member->id, 'due_at' => $this->since]);

    (new AggregateWeeklyReport($project->id, $this->since, $this->until))->handle();

    $report = WeeklyReport::sole();
    expect($report->project_id)->toBe($project->id)
        ->and($report->period_start->equalTo($this->since))->toBeTrue()
        ->and($report->period_end->equalTo($this->until))->toBeTrue()
        ->and($report->completed_count)->toBe(3)
        ->and($report->overdue_count)->toBe(2)
        ->and($report->open_by_assignee)->toBe([
            ['name' => 'Max', 'tasks' => 2],
            ['name' => 'Olive', 'tasks' => 1],
            ['name' => null, 'tasks' => 1],
        ]);
});

test('aggregating the same week again updates the report instead of adding one', function () {
    $project = Project::factory()->create();
    $job = new AggregateWeeklyReport($project->id, $this->since, $this->until);

    $job->handle();
    Task::factory()->for($project)->done()->create(['completed_at' => $this->since->addDay()]);
    $job->handle();

    expect(WeeklyReport::sole()->completed_count)->toBe(1);
});

test('the aggregate job skips a project deleted while it waited, and a cancelled batch', function () {
    $project = Project::factory()->create();

    [$job, $batch] = (new AggregateWeeklyReport($project->id, $this->since, $this->until))->withFakeBatch();
    $batch->cancel();
    $job->handle();

    $gone = new AggregateWeeklyReport($project->id, $this->since, $this->until);
    $project->delete();
    $gone->handle();

    expect(WeeklyReport::count())->toBe(0);
});

test('the command batches one aggregate job per project and lets the others finish when one fails', function () {
    Bus::fake();
    $first = Project::factory()->create();
    $second = Project::factory()->create();

    $this->artisan('reports:weekly')
        ->expectsOutputToContain('Dispatched the weekly report until 2026-12-14')
        ->assertSuccessful();

    Bus::assertBatchCount(1);
    Bus::assertBatched(fn (PendingBatch $batch) => $batch->name === 'Weekly report until 2026-12-14'
        && $batch->allowsFailures()
        && $batch->jobs->map(fn (AggregateWeeklyReport $job) => $job->projectId)->all() === [$first->id, $second->id]
        && $batch->jobs->every(fn (AggregateWeeklyReport $job) => $job->since->equalTo($this->since) && $job->until->equalTo($this->until)));
});

test('once every project is counted, each owner gets their own report', function () {
    Notification::fake();
    $owner = User::factory()->create();
    $member = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create(['name' => 'Launch']);
    addMember($project, $member);
    $other = Project::factory()->for($member, 'owner')->create();
    Task::factory()->for($project)->done()->create(['completed_at' => $this->since->addDay()]);

    $this->artisan('reports:weekly')->assertSuccessful();

    Notification::assertSentTimes(WeeklyReportReady::class, 2);
    Notification::assertSentTo(
        $owner,
        WeeklyReportReady::class,
        fn (WeeklyReportReady $notification) => $notification->report->project_id === $project->id
            && $notification->report->completed_count === 1,
    );
    Notification::assertSentTo(
        $member,
        WeeklyReportReady::class,
        fn (WeeklyReportReady $notification) => $notification->report->project_id === $other->id,
    );
});

test('the report email shows the counts', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create(['name' => 'Launch']);
    $report = WeeklyReport::create([
        'project_id' => $project->id,
        'period_start' => $this->since,
        'period_end' => $this->until,
        'completed_count' => 3,
        'overdue_count' => 2,
        'open_by_assignee' => [['name' => 'Max', 'tasks' => 2], ['name' => null, 'tasks' => 1]],
    ]);

    $owner->notify(new WeeklyReportReady($report));

    $email = deliveredEmails()->sole();
    $body = quoted_printable_decode($email->toString());

    expect($email->getEnvelope()->getRecipients()[0]->getAddress())->toBe($owner->email)
        ->and($body)->toContain('Subject: Weekly report: Launch')
        ->toContain('From 2026-12-07 00:00 to 2026-12-14 00:00 (UTC).')
        ->toContain('Completed this week: 3')
        ->toContain('Overdue now: 2')
        ->toContain('Max: 2')
        ->toContain('Unassigned: 1')
        ->toContain(route('projects.show', $project));
});

test('a failed email is retried on its own without sending the other reports again', function () {
    config(['queue.default' => 'database']);
    Log::spy();
    $first = User::factory()->create();
    $broken = User::factory()->create(['email' => 'not an address']);
    Project::factory()->for($first, 'owner')->create();
    $failing = Project::factory()->for($broken, 'owner')->create();
    $work = fn () => $this->artisan('queue:work', ['--stop-when-empty' => true, '--sleep' => 0])->assertSuccessful();

    $this->artisan('reports:weekly')->assertSuccessful();
    $work();
    expect(deliveredEmails())->toHaveCount(1);

    // The notification is tried three times, 10 seconds and then a minute apart.
    $this->travel(10)->seconds();
    $work();
    $this->travel(60)->seconds();
    $work();

    expect(DB::table('failed_jobs')->count())->toBe(1)
        ->and(deliveredEmails())->toHaveCount(1);
    Log::shouldHaveReceived('error')
        ->withArgs(fn (string $message, array $context) => $message === 'The weekly report could not be sent.'
            && $context['project_id'] === $failing->id)
        ->once();

    $broken->update(['email' => 'fixed@example.com']);
    $this->artisan('queue:retry', ['id' => ['all']])->assertSuccessful();
    $work();

    $recipients = deliveredEmails()->map(fn ($email) => $email->getEnvelope()->getRecipients()[0]->getAddress());
    expect($recipients->all())->toBe([$first->email, 'fixed@example.com'])
        ->and(DB::table('failed_jobs')->count())->toBe(0);
});

test('a failed aggregate job is logged with its batch', function () {
    Log::spy();
    $project = Project::factory()->create();
    [$job] = (new AggregateWeeklyReport($project->id, $this->since, $this->until))->withFakeBatch('batch-1');

    $job->failed(new RuntimeException('The database went away.'));

    Log::shouldHaveReceived('error')
        ->withArgs(fn (string $message, array $context) => $message === 'The weekly report could not be aggregated.'
            && $context === ['project_id' => $project->id, 'batch_id' => 'batch-1', 'exception' => 'The database went away.'])
        ->once();
});

test('delivering sends only the reports of the week it was given', function () {
    Notification::fake();
    $project = Project::factory()->create();
    foreach ([$this->until, $this->until->subWeek()] as $until) {
        WeeklyReport::create([
            'project_id' => $project->id,
            'period_start' => $until->subWeek(),
            'period_end' => $until,
            'completed_count' => 0,
            'overdue_count' => 0,
            'open_by_assignee' => [],
        ]);
    }

    (new DeliverWeeklyReports($this->until))->handle();

    Notification::assertSentTimes(WeeklyReportReady::class, 1);
    Notification::assertSentTo(
        $project->owner,
        WeeklyReportReady::class,
        fn (WeeklyReportReady $notification) => $notification->report->period_end->equalTo($this->until),
    );
});

test('completing a task stamps when it was completed, and reopening clears it', function () {
    $task = Task::factory()->create();
    expect($task->completed_at)->toBeNull();

    $task->update(['status' => TaskStatus::Done]);
    expect($task->fresh()->completed_at->equalTo(now()))->toBeTrue();

    $this->travel(1)->hour();
    $task->update(['title' => 'Renamed']);
    expect($task->fresh()->completed_at->equalTo($this->until->addHours(8)))->toBeTrue();

    $task->update(['status' => TaskStatus::Doing]);
    expect($task->fresh()->completed_at)->toBeNull();
});

test('the weekly report is scheduled on monday mornings on one server', function () {
    /** @var Event $event */
    $event = collect(app(Schedule::class)->events())
        ->sole(fn (Event $event) => str_contains((string) $event->command, 'reports:weekly'));

    expect($event->expression)->toBe('0 8 * * 1')
        ->and($event->onOneServer)->toBeTrue();
});
