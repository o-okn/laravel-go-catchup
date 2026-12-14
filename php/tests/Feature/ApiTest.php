<?php

use App\Events\TaskAssigned;
use App\Models\Project;
use App\Models\Task;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\Event;
use Illuminate\Testing\Fluent\AssertableJson;

uses(RefreshDatabase::class);

function apiToken(User $user): string
{
    return $user->createToken('test')->plainTextToken;
}

test('api tokens are issued for a valid password', function () {
    $user = User::factory()->create();

    $token = $this->postJson(route('api.tokens.store'), [
        'email' => $user->email,
        'password' => 'password',
        'device_name' => 'cli',
    ])->assertCreated()->json('token');

    [$id, $secret] = explode('|', $token, 2);
    $this->assertDatabaseHas('personal_access_tokens', [
        'id' => $id,
        'tokenable_id' => $user->id,
        'name' => 'cli',
        'token' => hash('sha256', $secret),
    ]);

    $this->withToken($token)->getJson(route('api.projects.index'))->assertOk();
});

test('api tokens need the right password', function () {
    $user = User::factory()->create();

    $this->postJson(route('api.tokens.store'), [
        'email' => $user->email,
        'password' => 'wrong-password',
        'device_name' => 'cli',
    ])->assertUnprocessable()->assertJsonPath('errors.email.0', 'The provided credentials are incorrect.');

    $this->postJson(route('api.tokens.store'), [])
        ->assertUnprocessable()
        ->assertJsonValidationErrors(['email', 'password', 'device_name']);

    $this->assertDatabaseCount('personal_access_tokens', 0);
});

test('the api rejects requests without a valid token', function () {
    $project = Project::factory()->create();
    $task = taskIn($project);

    $this->getJson(route('api.projects.index'))->assertUnauthorized()->assertExactJson(['message' => 'Unauthenticated.']);
    $this->withToken('not-a-token')->getJson(route('api.projects.index'))->assertUnauthorized();
    $this->getJson(route('api.projects.tasks.index', $project))->assertUnauthorized();
    $this->postJson(route('api.projects.tasks.store', $project), ['title' => 'x', 'priority' => 1])->assertUnauthorized();
    $this->patchJson(route('api.projects.tasks.update', [$project, $task]), ['status' => 'done'])->assertUnauthorized();
});

test('a revoked token stops working', function () {
    $user = User::factory()->create();
    $token = apiToken($user);
    $other = apiToken($user);

    $this->withToken($token)->deleteJson(route('api.tokens.destroy'))->assertNoContent();

    // The guard keeps the user it found for the rest of the test's application.
    $this->app['auth']->forgetGuards();

    $this->withToken($token)->getJson(route('api.projects.index'))->assertUnauthorized();
    $this->withToken($other)->getJson(route('api.projects.index'))->assertOk();
});

test('unverified users cannot use the api', function () {
    $user = User::factory()->unverified()->create();

    $this->withToken(apiToken($user))->getJson(route('api.projects.index'))->assertForbidden();
});

test('the api lists only the user\'s projects', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    addMember($project, User::factory()->create());
    Project::factory()->create();

    $this->withToken(apiToken($user))
        ->getJson(route('api.projects.index'))
        ->assertOk()
        ->assertJson(fn (AssertableJson $json) => $json
            ->has('data', 1)
            ->has('data.0', fn (AssertableJson $json) => $json
                ->where('id', $project->id)
                ->where('name', $project->name)
                ->where('description', $project->description)
                ->where('members_count', 2)
                ->has('created_at')
                ->has('updated_at')
            )
        );
});

test('the api lists a project\'s tasks a page at a time', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    Task::factory()->count(16)->for($project)->for($user, 'creator')->create();
    $assigned = Task::factory()->for($project)->for($user, 'creator')->create(['assignee_id' => $user->id]);
    Task::factory()->for($project)->for($user, 'creator')->trashed()->create();
    Task::factory()->create();
    $token = apiToken($user);

    $this->withToken($token)
        ->getJson(route('api.projects.tasks.index', $project))
        ->assertOk()
        ->assertJson(fn (AssertableJson $json) => $json
            ->has('data', 15)
            ->has('data.0', fn (AssertableJson $json) => $json
                ->where('id', $assigned->id)
                ->where('project_id', $project->id)
                ->where('title', $assigned->title)
                ->has('body')
                ->where('status', $assigned->status->value)
                ->where('priority', $assigned->priority->value)
                ->has('due_at')
                ->has('assignee', fn (AssertableJson $json) => $json
                    ->where('id', $user->id)
                    ->where('name', $user->name)
                    ->missing('email')
                )
                ->has('created_at')
                ->has('updated_at')
            )
            ->has('links', fn (AssertableJson $json) => $json->hasAll(['first', 'last', 'prev', 'next']))
            ->where('meta.current_page', 1)
            ->where('meta.per_page', 15)
            ->where('meta.total', 17)
            ->where('meta.last_page', 2)
            ->etc()
        );

    $this->withToken($token)
        ->getJson(route('api.projects.tasks.index', [$project, 'page' => 2]))
        ->assertOk()
        ->assertJsonCount(2, 'data')
        ->assertJsonPath('data.1.assignee', null);
});

test('non-members get a 403 from the api', function () {
    $project = Project::factory()->create();
    $task = taskIn($project);
    $token = apiToken(User::factory()->create());

    $this->withToken($token)->getJson(route('api.projects.tasks.index', $project))->assertForbidden();
    $this->withToken($token)->postJson(route('api.projects.tasks.store', $project), ['title' => 'Sneaky', 'priority' => 1])->assertForbidden();
    $this->withToken($token)->patchJson(route('api.projects.tasks.update', [$project, $task]), ['title' => 'Sneaky'])->assertForbidden();

    $this->assertDatabaseMissing('tasks', ['title' => 'Sneaky']);
});

test('members can create a task through the api', function () {
    Event::fake([TaskAssigned::class]);
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);

    $response = $this->withToken(apiToken($member))->postJson(route('api.projects.tasks.store', $project), [
        'title' => 'Write the release notes',
        'priority' => 3,
        'due_at' => '2026-12-24',
        'assignee_id' => $owner->id,
    ])->assertCreated();

    $task = Task::where('title', 'Write the release notes')->sole();
    $response->assertJson(fn (AssertableJson $json) => $json
        ->has('data', fn (AssertableJson $json) => $json
            ->where('id', $task->id)
            ->where('status', 'todo')
            ->where('priority', 3)
            ->where('due_at', '2026-12-24T23:59:59.000000Z')
            ->where('assignee', ['id' => $owner->id, 'name' => $owner->name])
            ->etc()
        )
    );
    $this->assertDatabaseHas('tasks', ['id' => $task->id, 'project_id' => $project->id, 'creator_id' => $member->id]);
    Event::assertDispatched(TaskAssigned::class, fn (TaskAssigned $event) => $event->task->is($task));
});

test('the api rejects an invalid task with a 422', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $outsider = User::factory()->create();

    $this->withToken(apiToken($user))
        ->postJson(route('api.projects.tasks.store', $project), [
            'title' => '',
            'priority' => 9,
            'assignee_id' => $outsider->id,
        ])
        ->assertUnprocessable()
        ->assertJsonValidationErrors(['title', 'priority', 'assignee_id'])
        ->assertJsonPath('errors.assignee_id.0', 'The assignee must be a member of this project.');

    $this->assertDatabaseCount('tasks', 0);
});

test('members can update a task through the api', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);
    $token = apiToken($user);

    $this->withToken($token)
        ->patchJson(route('api.projects.tasks.update', [$project, $task]), ['status' => 'done'])
        ->assertOk()
        ->assertJsonPath('data.status', 'done')
        ->assertJsonPath('data.title', $task->title);

    $this->assertDatabaseHas('tasks', ['id' => $task->id, 'status' => 'done', 'title' => $task->title]);

    $this->withToken($token)
        ->patchJson(route('api.projects.tasks.update', [$project, $task]), ['status' => 'blocked'])
        ->assertUnprocessable()
        ->assertJsonValidationErrors(['status']);
});

test('the api cannot reach a task through another project', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $elsewhere = Task::factory()->create();

    $this->withToken(apiToken($user))
        ->patchJson(route('api.projects.tasks.update', [$project, $elsewhere]), ['title' => 'Moved'])
        ->assertNotFound();
});
