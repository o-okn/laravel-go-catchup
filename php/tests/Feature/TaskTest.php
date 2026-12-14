<?php

use App\Enums\TaskPriority;
use App\Enums\TaskStatus;
use App\Models\Project;
use App\Models\Task;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Inertia\Testing\AssertableInertia as Assert;

uses(RefreshDatabase::class);

function taskIn(Project $project, ?User $creator = null): Task
{
    return Task::factory()->for($project)->for($creator ?? User::factory(), 'creator')->create();
}

test('guests are redirected from tasks to the login page', function () {
    $project = Project::factory()->create();

    $this->get(route('projects.tasks.index', $project))->assertRedirect(route('login'));
});

test('members can create a task', function () {
    $project = Project::factory()->create();
    $member = User::factory()->create();
    addMember($project, $member);

    $this->actingAs($member)
        ->get(route('projects.tasks.create', $project))
        ->assertOk()
        ->assertInertia(fn (Assert $page) => $page->component('tasks/create')->has('members', 2));

    $response = $this->actingAs($member)->post(route('projects.tasks.store', $project), [
        'title' => 'Write the release notes',
        'body' => 'Cover the new filters.',
        'priority' => '3',
        'due_at' => '2026-12-24',
        'assignee_id' => $member->id,
    ]);

    $task = Task::where('title', 'Write the release notes')->sole();
    $response->assertRedirect(route('projects.tasks.show', [$project, $task]));

    expect($task->project_id)->toBe($project->id)
        ->and($task->status)->toBe(TaskStatus::Todo)
        ->and($task->priority)->toBe(TaskPriority::High)
        ->and($task->assignee_id)->toBe($member->id)
        ->and($task->creator_id)->toBe($member->id)
        ->and($task->due_at->toIso8601ZuluString())->toBe('2026-12-24T23:59:59Z');
});

test('a task needs a title and a valid priority', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();

    $this->actingAs($user)
        ->from(route('projects.tasks.create', $project))
        ->post(route('projects.tasks.store', $project), [
            'title' => '',
            'priority' => '9',
            'status' => 'blocked',
            'due_at' => 'someday',
        ])
        ->assertRedirect(route('projects.tasks.create', $project))
        ->assertSessionHasErrors(['title', 'priority', 'status', 'due_at']);

    $this->assertDatabaseCount('tasks', 0);
});

test('only members can be assigned', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $outsider = User::factory()->create();
    $task = taskIn($project, $user);

    $this->actingAs($user)
        ->post(route('projects.tasks.store', $project), [
            'title' => 'Mine',
            'priority' => '2',
            'assignee_id' => $outsider->id,
        ])
        ->assertSessionHasErrors(['assignee_id' => 'The assignee must be a member of this project.']);

    $this->actingAs($user)
        ->patch(route('projects.tasks.update', [$project, $task]), ['assignee_id' => $outsider->id])
        ->assertSessionHasErrors('assignee_id');

    $this->assertDatabaseCount('tasks', 1);
    $this->assertDatabaseMissing('tasks', ['assignee_id' => $outsider->id]);
});

test('members can edit a task', function () {
    $project = Project::factory()->create();
    $member = User::factory()->create();
    addMember($project, $member);
    $task = taskIn($project, $member);

    $this->actingAs($member)
        ->get(route('projects.tasks.show', [$project, $task]))
        ->assertOk()
        ->assertInertia(fn (Assert $page) => $page->component('tasks/show')->where('task.id', $task->id));

    $this->actingAs($member)
        ->get(route('projects.tasks.edit', [$project, $task]))
        ->assertOk()
        ->assertInertia(fn (Assert $page) => $page->component('tasks/edit'));

    $this->actingAs($member)
        ->put(route('projects.tasks.update', [$project, $task]), [
            'title' => 'Renamed',
            'body' => '',
            'status' => 'doing',
            'priority' => '1',
            'due_at' => '',
            'assignee_id' => $member->id,
        ])
        ->assertRedirect(route('projects.tasks.show', [$project, $task]));

    $task->refresh();
    expect($task->title)->toBe('Renamed')
        ->and($task->body)->toBeNull()
        ->and($task->status)->toBe(TaskStatus::Doing)
        ->and($task->priority)->toBe(TaskPriority::Low)
        ->and($task->due_at)->toBeNull()
        ->and($task->assignee_id)->toBe($member->id);
});

test('changing the status leaves the other fields alone', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = Task::factory()->for($project)->for($user, 'creator')->create([
        'title' => 'Keep me',
        'assignee_id' => $user->id,
    ]);
    $dueAt = $task->due_at;

    foreach ([TaskStatus::Doing, TaskStatus::Done, TaskStatus::Todo] as $status) {
        $this->actingAs($user)
            ->patch(route('projects.tasks.update', [$project, $task]), ['status' => $status->value])
            ->assertRedirect(route('projects.tasks.show', [$project, $task]));

        $task->refresh();
        expect($task->status)->toBe($status)
            ->and($task->title)->toBe('Keep me')
            ->and($task->assignee_id)->toBe($user->id)
            ->and($task->due_at->equalTo($dueAt))->toBeTrue();
    }

    $this->actingAs($user)
        ->patch(route('projects.tasks.update', [$project, $task]), ['status' => ''])
        ->assertSessionHasErrors('status');
});

test('members can trash a task', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);

    $this->actingAs($user)
        ->delete(route('projects.tasks.destroy', [$project, $task]))
        ->assertRedirect(route('projects.tasks.index', $project));

    $this->assertSoftDeleted($task);
    $this->actingAs($user)->get(route('projects.tasks.show', [$project, $task]))->assertNotFound();
    $this->actingAs($user)
        ->get(route('projects.tasks.index', $project))
        ->assertInertia(fn (Assert $page) => $page->where('tasks.total', 0));
});

test('outsiders cannot touch tasks', function () {
    $project = Project::factory()->create();
    $task = taskIn($project);
    $outsider = User::factory()->create();

    $this->actingAs($outsider)->get(route('projects.tasks.index', $project))->assertNotFound();
    $this->actingAs($outsider)->get(route('projects.tasks.create', $project))->assertNotFound();
    $this->actingAs($outsider)
        ->post(route('projects.tasks.store', $project), ['title' => 'Sneaky', 'priority' => '2'])
        ->assertNotFound();
    $this->actingAs($outsider)->get(route('projects.tasks.show', [$project, $task]))->assertNotFound();
    $this->actingAs($outsider)->get(route('projects.tasks.edit', [$project, $task]))->assertNotFound();
    $this->actingAs($outsider)
        ->patch(route('projects.tasks.update', [$project, $task]), ['status' => 'done'])
        ->assertNotFound();
    $this->actingAs($outsider)->delete(route('projects.tasks.destroy', [$project, $task]))->assertNotFound();

    expect($task->fresh())->status->toBe(TaskStatus::Todo)->trashed()->toBeFalse();
    $this->assertDatabaseMissing('tasks', ['title' => 'Sneaky']);
});

test('a task cannot be reached through another project', function () {
    $user = User::factory()->create();
    $mine = Project::factory()->for($user, 'owner')->create();
    $theirs = Project::factory()->create();
    $task = taskIn($theirs);
    $route = [$mine, $task];

    $this->actingAs($user)->get(route('projects.tasks.show', $route))->assertNotFound();
    $this->actingAs($user)->get(route('projects.tasks.edit', $route))->assertNotFound();
    $this->actingAs($user)->patch(route('projects.tasks.update', $route), ['status' => 'done'])->assertNotFound();
    $this->actingAs($user)->delete(route('projects.tasks.destroy', $route))->assertNotFound();

    expect($task->fresh())->status->toBe(TaskStatus::Todo)->trashed()->toBeFalse();
});

test('the task list filters by status, assignee, and overdue', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $other = User::factory()->create();
    addMember($project, $other);
    $tasks = Task::factory()->for($project)->for($user, 'creator');

    $doing = $tasks->doing()->create();
    $mine = $tasks->create(['assignee_id' => $user->id]);
    $overdue = $tasks->overdue()->create();
    $tasks->done()->overdue()->create();
    $tasks->trashed()->create();
    Task::factory()->create();

    $index = fn (array $query = []) => $this->actingAs($user)
        ->get(route('projects.tasks.index', ['project' => $project, ...$query]));

    $index()->assertOk()->assertInertia(fn (Assert $page) => $page
        ->component('tasks/index')
        ->where('tasks.total', 4));
    $index(['status' => 'doing'])->assertInertia(fn (Assert $page) => $page
        ->where('tasks.total', 1)
        ->where('tasks.data.0.id', $doing->id));
    $index(['assignee' => $user->id])->assertInertia(fn (Assert $page) => $page
        ->where('tasks.total', 1)
        ->where('tasks.data.0.id', $mine->id)
        ->where('tasks.data.0.assignee.id', $user->id));
    $index(['overdue' => '1'])->assertInertia(fn (Assert $page) => $page
        ->where('tasks.total', 1)
        ->where('tasks.data.0.id', $overdue->id));
    $index(['status' => 'bogus', 'sort' => 'evil'])->assertOk()->assertInertia(fn (Assert $page) => $page
        ->where('tasks.total', 4)
        ->where('filters.status', null)
        ->where('filters.sort', ''));
});

test('the task list sorts by due date and priority', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $tasks = Task::factory()->for($project)->for($user, 'creator');

    $later = $tasks->create(['due_at' => now()->addDays(3), 'priority' => TaskPriority::High]);
    $sooner = $tasks->create(['due_at' => now()->addDay(), 'priority' => TaskPriority::Low]);
    $undated = $tasks->withoutDueDate()->create(['priority' => TaskPriority::Medium]);

    $order = fn (array $query) => collect($this->actingAs($user)
        ->get(route('projects.tasks.index', ['project' => $project, ...$query]))
        ->inertiaProps('tasks.data'))->pluck('id')->all();

    expect($order([]))->toBe([$undated->id, $sooner->id, $later->id])
        ->and($order(['sort' => 'due_at']))->toBe([$sooner->id, $later->id, $undated->id])
        ->and($order(['sort' => 'priority']))->toBe([$later->id, $undated->id, $sooner->id]);
});

test('the task list paginates and keeps the filters', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $tasks = Task::factory()->for($project)->for($user, 'creator');
    $tasks->doing()->count(17)->create();
    $tasks->count(3)->create();

    $this->actingAs($user)
        ->get(route('projects.tasks.index', ['project' => $project, 'status' => 'doing']))
        ->assertInertia(fn (Assert $page) => $page
            ->where('tasks.total', 17)
            ->where('tasks.last_page', 2)
            ->has('tasks.data', 15)
            ->where('tasks.next_page_url', fn (string $url) => str_ends_with($url, '?status=doing&page=2')));

    $this->actingAs($user)
        ->get(route('projects.tasks.index', ['project' => $project, 'status' => 'doing', 'page' => 2]))
        ->assertInertia(fn (Assert $page) => $page
            ->where('tasks.current_page', 2)
            ->has('tasks.data', 2));
});

test('removing a member unassigns their tasks', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);
    $task = Task::factory()->for($project)->create(['assignee_id' => $member->id]);
    $elsewhere = Task::factory()->create(['assignee_id' => $member->id]);

    $this->actingAs($owner)
        ->delete(route('projects.members.destroy', [$project, $member]))
        ->assertRedirect(route('projects.show', $project));

    expect($task->fresh()->assignee_id)->toBeNull()
        ->and($elsewhere->fresh()->assignee_id)->toBe($member->id);
});
