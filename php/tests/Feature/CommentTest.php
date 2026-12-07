<?php

use App\Models\Comment;
use App\Models\Project;
use App\Models\Task;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Inertia\Testing\AssertableInertia as Assert;

uses(RefreshDatabase::class);

function commentOn(Task $task, User $user): Comment
{
    return Comment::factory()->for($task)->for($user)->create();
}

test('members can comment on a task', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);
    $task = taskIn($project, $owner);

    $this->actingAs($member)
        ->post(route('projects.tasks.comments.store', [$project, $task]), ['body' => 'Looks good to me.'])
        ->assertRedirect(route('projects.tasks.show', [$project, $task]));

    $this->assertDatabaseHas('comments', ['task_id' => $task->id, 'user_id' => $member->id, 'body' => 'Looks good to me.']);
    $this->actingAs($owner)
        ->get(route('projects.tasks.show', [$project, $task]))
        ->assertOk()
        ->assertInertia(fn (Assert $page) => $page
            ->component('tasks/show')
            ->where('task.comments.0.body', 'Looks good to me.')
            ->where('task.comments.0.user.name', $member->name));
});

test('a comment needs a body', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);

    $this->actingAs($user)
        ->from(route('projects.tasks.show', [$project, $task]))
        ->post(route('projects.tasks.comments.store', [$project, $task]), ['body' => '  '])
        ->assertRedirect(route('projects.tasks.show', [$project, $task]))
        ->assertSessionHasErrors('body');

    $this->assertDatabaseCount('comments', 0);
});

test('the task page lists comments oldest first', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);
    $first = commentOn($task, $user);
    $second = commentOn($task, $user);

    $this->actingAs($user)
        ->get(route('projects.tasks.show', [$project, $task]))
        ->assertInertia(fn (Assert $page) => $page
            ->where('task.comments.0.id', $first->id)
            ->where('task.comments.1.id', $second->id));
});

test('only the author can delete a comment', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $author = User::factory()->create();
    addMember($project, $author);
    $task = taskIn($project, $owner);
    $comment = commentOn($task, $author);
    $route = route('projects.tasks.comments.destroy', [$project, $task, $comment]);

    $this->actingAs($owner)->delete($route)->assertForbidden();
    $this->assertModelExists($comment);

    $this->actingAs($author)->delete($route)->assertRedirect(route('projects.tasks.show', [$project, $task]));
    $this->assertModelMissing($comment);
});

test('outsiders cannot comment', function () {
    $project = Project::factory()->create();
    $task = taskIn($project);
    $outsider = User::factory()->create();
    $comment = commentOn($task, $outsider);

    $this->actingAs($outsider)
        ->post(route('projects.tasks.comments.store', [$project, $task]), ['body' => 'Sneaky'])
        ->assertNotFound();
    $this->actingAs($outsider)
        ->delete(route('projects.tasks.comments.destroy', [$project, $task, $comment]))
        ->assertNotFound();

    $this->assertModelExists($comment);
    $this->assertDatabaseMissing('comments', ['body' => 'Sneaky']);
});

test('a comment cannot be deleted through another task', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $task = taskIn($project, $user);
    $other = taskIn($project, $user);
    $comment = commentOn($other, $user);

    $this->actingAs($user)
        ->delete(route('projects.tasks.comments.destroy', [$project, $task, $comment]))
        ->assertNotFound();

    $this->assertModelExists($comment);
});
