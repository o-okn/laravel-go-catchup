<?php

use App\Models\Comment;
use App\Models\Project;
use App\Models\Tag;
use App\Models\Task;
use App\Models\User;
use Illuminate\Database\LazyLoadingViolationException;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\DB;
use Inertia\Testing\AssertableInertia as Assert;

uses(RefreshDatabase::class);

function tagIn(Project $project, string $name): Tag
{
    return Tag::factory()->for($project)->create(['name' => $name]);
}

test('members can create a tag in their project', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);
    $task = taskIn($project, $owner);
    $taskPage = route('projects.tasks.show', [$project, $task]);

    $this->actingAs($member)
        ->from($taskPage)
        ->post(route('projects.tags.store', $project), ['name' => 'bug'])
        ->assertRedirect($taskPage);

    $this->assertDatabaseHas('tags', ['project_id' => $project->id, 'name' => 'bug']);
    $this->actingAs($member)
        ->get($taskPage)
        ->assertInertia(fn (Assert $page) => $page->where('tags.0.name', 'bug'));
});

test('a tag name is unique within its project', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $other = Project::factory()->for($user, 'owner')->create();
    tagIn($project, 'bug');

    $this->actingAs($user)
        ->from(route('projects.show', $project))
        ->post(route('projects.tags.store', $project), ['name' => 'bug'])
        ->assertSessionHasErrors('name');
    $this->actingAs($user)
        ->from(route('projects.show', $project))
        ->post(route('projects.tags.store', $project), ['name' => ''])
        ->assertSessionHasErrors('name');
    $this->actingAs($user)
        ->from(route('projects.show', $other))
        ->post(route('projects.tags.store', $other), ['name' => 'bug'])
        ->assertSessionHasNoErrors()
        ->assertRedirect(route('projects.show', $other));

    $this->assertDatabaseCount('tags', 2);
});

test('members can set a task\'s tags', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);
    $bug = tagIn($project, 'bug');
    $docs = tagIn($project, 'docs');
    $urgent = tagIn($project, 'urgent');
    $route = route('projects.tasks.tags.update', [$project, $task]);
    $taskPage = route('projects.tasks.show', [$project, $task]);

    $this->actingAs($user)->put($route, ['tag_ids' => [$bug->id, $docs->id]])->assertRedirect($taskPage);
    $this->actingAs($user)
        ->get($taskPage)
        ->assertInertia(fn (Assert $page) => $page
            ->has('task.tags', 2)
            ->where('task.tags.0.name', 'bug')
            ->where('task.tags.1.name', 'docs'));

    $this->actingAs($user)->put($route, ['tag_ids' => [$docs->id, $urgent->id]])->assertRedirect($taskPage);
    expect($task->tags()->pluck('tags.id')->sort()->values()->all())->toBe([$docs->id, $urgent->id]);

    $this->actingAs($user)->put($route, [])->assertRedirect($taskPage);
    expect($task->tags()->count())->toBe(0);
});

test('a task only takes tags from its project', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);
    $elsewhere = Tag::factory()->create();

    $this->actingAs($user)
        ->from(route('projects.tasks.show', [$project, $task]))
        ->put(route('projects.tasks.tags.update', [$project, $task]), ['tag_ids' => [$elsewhere->id]])
        ->assertSessionHasErrors('tag_ids.0');

    $this->assertDatabaseCount('tag_task', 0);
});

test('outsiders cannot tag tasks', function () {
    $project = Project::factory()->create();
    $task = taskIn($project);
    $tag = tagIn($project, 'bug');
    $outsider = User::factory()->create();

    $this->actingAs($outsider)->post(route('projects.tags.store', $project), ['name' => 'sneaky'])->assertNotFound();
    $this->actingAs($outsider)
        ->put(route('projects.tasks.tags.update', [$project, $task]), ['tag_ids' => [$tag->id]])
        ->assertNotFound();

    $this->assertDatabaseMissing('tags', ['name' => 'sneaky']);
    $this->assertDatabaseCount('tag_task', 0);
});

test('a task cannot be tagged through another project', function () {
    $user = User::factory()->create();
    $mine = Project::factory()->for($user, 'owner')->create();
    $theirs = Project::factory()->create();
    $task = taskIn($theirs);

    $this->actingAs($user)
        ->put(route('projects.tasks.tags.update', [$mine, $task]), ['tag_ids' => []])
        ->assertNotFound();
});

test('the task list shows tags, comment counts, and assignees', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = Task::factory()->for($project)->for($user, 'creator')->for($user, 'assignee')->create();
    $task->tags()->attach([tagIn($project, 'docs')->id, tagIn($project, 'bug')->id]);
    commentOn($task, $user);
    commentOn($task, $user);
    commentOn($task, $user);

    $this->actingAs($user)
        ->get(route('projects.tasks.index', $project))
        ->assertInertia(fn (Assert $page) => $page
            ->where('tasks.data.0.assignee.name', $user->name)
            ->where('tasks.data.0.comments_count', 3)
            ->where('tasks.data.0.tags.0.name', 'bug')
            ->where('tasks.data.0.tags.1.name', 'docs'));
});

test('the task list runs the same queries however many tasks it shows', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $addTaskWithEverything = function () use ($project, $user) {
        $assignee = User::factory()->create();
        addMember($project, $assignee);
        $task = Task::factory()->for($project)->for($user, 'creator')->for($assignee, 'assignee')->create();
        $task->tags()->attach(tagIn($project, "tag-{$task->id}"));
        Comment::factory()->count(2)->for($task)->for($assignee)->create();
    };
    $queriesForTheList = function (int $tasks) use ($project, $user): int {
        DB::flushQueryLog();
        DB::enableQueryLog();
        $this->actingAs($user)
            ->get(route('projects.tasks.index', $project))
            ->assertOk()
            ->assertInertia(fn (Assert $page) => $page->where('tasks.total', $tasks));
        DB::disableQueryLog();

        return count(DB::getQueryLog());
    };

    $addTaskWithEverything();
    $one = $queriesForTheList(1);
    foreach (range(1, 9) as $_) {
        $addTaskWithEverything();
    }
    $ten = $queriesForTheList(10);

    expect($ten)->toBe($one);
});

test('the task page runs the same queries however many comments it has', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);
    $queriesForThePage = function () use ($project, $task, $user): int {
        DB::flushQueryLog();
        DB::enableQueryLog();
        $this->actingAs($user)->get(route('projects.tasks.show', [$project, $task]))->assertOk();
        DB::disableQueryLog();

        return count(DB::getQueryLog());
    };

    commentOn($task, $user);
    $one = $queriesForThePage();
    foreach (range(1, 5) as $_) {
        $author = User::factory()->create();
        addMember($project, $author);
        commentOn($task, $author);
    }
    $six = $queriesForThePage();

    expect($six)->toBe($one);
});

test('lazy loading from a list is an error outside production', function () {
    $project = Project::factory()->create();
    taskIn($project);
    taskIn($project);

    expect(fn () => $project->tasks()->get()->first()->tags)->toThrow(LazyLoadingViolationException::class);
});
