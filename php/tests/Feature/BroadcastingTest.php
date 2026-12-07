<?php

use App\Enums\TaskStatus;
use App\Events\TaskStatusChanged;
use App\Models\Project;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\Event;

uses(RefreshDatabase::class);

test('changing the status broadcasts to the project', function () {
    Event::fake([TaskStatusChanged::class]);
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);

    $this->actingAs($user)
        ->patch(route('projects.tasks.update', [$project, $task]), ['status' => 'doing'])
        ->assertRedirect(route('projects.tasks.show', [$project, $task]));

    Event::assertDispatchedTimes(TaskStatusChanged::class, 1);
    Event::assertDispatched(function (TaskStatusChanged $event) use ($project, $task) {
        $channels = collect($event->broadcastOn())->map(fn ($channel) => $channel->name)->all();

        return $channels === ["private-projects.{$project->id}"]
            && $event->broadcastWith() === [
                'project_id' => $project->id,
                'task_id' => $task->id,
                'status' => TaskStatus::Doing,
            ];
    });
});

test('the status broadcast skips the tab that changed it', function () {
    Event::fake([TaskStatusChanged::class]);
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);

    $this->actingAs($user)
        ->withHeader('X-Socket-ID', '123.456')
        ->patch(route('projects.tasks.update', [$project, $task]), ['status' => 'done'])
        ->assertRedirect();

    Event::assertDispatched(TaskStatusChanged::class, fn (TaskStatusChanged $event) => $event->socket === '123.456');
});

test('edits that keep the status broadcast nothing', function () {
    Event::fake([TaskStatusChanged::class]);
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);
    $task->update(['status' => TaskStatus::Doing]);

    $this->actingAs($user)
        ->patch(route('projects.tasks.update', [$project, $task]), ['title' => 'Renamed'])
        ->assertRedirect();
    $this->actingAs($user)
        ->patch(route('projects.tasks.update', [$project, $task]), ['status' => 'doing'])
        ->assertRedirect();

    Event::assertNotDispatched(TaskStatusChanged::class);
});

test('changing the status through the api broadcasts it', function () {
    Event::fake([TaskStatusChanged::class]);
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);

    $this->withToken(apiToken($user))
        ->patchJson(route('api.projects.tasks.update', [$project, $task]), ['status' => 'done'])
        ->assertOk();

    Event::assertDispatched(
        TaskStatusChanged::class,
        fn (TaskStatusChanged $event) => $event->task->is($task) && $event->task->status === TaskStatus::Done && $event->socket === null,
    );
});

test('the task pages reload when a status changes', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);
    $listener = [
        'channel' => ['name' => "projects.{$project->id}", 'type' => 'private'],
        'events' => [TaskStatusChanged::class],
    ];

    $liveProps = fn (string $url) => $this->actingAs($user)->get($url)->assertOk()->viewData('page')['liveProps'];

    expect($liveProps(route('projects.tasks.index', $project))['tasks']['listeners'])->toBe([$listener])
        ->and($liveProps(route('projects.tasks.show', [$project, $task]))['task']['listeners'])->toBe([$listener]);
});

describe('the project channel', function () {
    beforeEach(function () {
        // Only a Pusher-compatible connection signs subscriptions; Reverb needn't be running.
        config([
            'broadcasting.default' => 'reverb',
            'broadcasting.connections.reverb.key' => 'test-key',
            'broadcasting.connections.reverb.secret' => 'test-secret',
            'broadcasting.connections.reverb.app_id' => 'test-app',
        ]);
        // Channels were registered on the default connection at boot (null in phpunit.xml).
        require base_path('routes/channels.php');
    });

    test('only members can listen to a project', function () {
        $owner = User::factory()->create();
        $project = Project::factory()->for($owner, 'owner')->create();
        $member = User::factory()->create();
        addMember($project, $member);
        $outsider = User::factory()->create();
        $subscribe = fn (string $channel) => $this->post('/broadcasting/auth', [
            'socket_id' => '123.456',
            'channel_name' => $channel,
        ]);

        $this->actingAs($owner);
        $subscribe("private-projects.{$project->id}")->assertOk()->assertJsonStructure(['auth']);
        $subscribe('private-projects.999999')->assertForbidden();

        $this->actingAs($member);
        $subscribe("private-projects.{$project->id}")->assertOk();

        $this->actingAs($outsider);
        $subscribe("private-projects.{$project->id}")->assertForbidden();
    });

    test('guests cannot listen to a project', function () {
        $project = Project::factory()->create();

        $this->post('/broadcasting/auth', [
            'socket_id' => '123.456',
            'channel_name' => "private-projects.{$project->id}",
        ])->assertForbidden();
    });
});
