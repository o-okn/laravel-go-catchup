<?php

use App\Enums\TaskPriority;
use App\Enums\TaskStatus;
use App\Models\Comment;
use App\Models\Project;
use App\Models\Tag;
use App\Models\Task;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\DB;

uses(RefreshDatabase::class);

test('task relationships load lazily or eagerly', function () {
    $user = User::factory()->create();
    $project = Project::factory()->for($user, 'owner')->create();
    $tag = Tag::factory()->for($project)->create();
    $task = Task::factory()
        ->for($project)
        ->for($user, 'creator')
        ->for($user, 'assignee')
        ->hasAttached($tag)
        ->create();
    Comment::factory(2)->for($task)->for($user)->create();

    $found = Task::find($task->id);

    DB::enableQueryLog();
    expect($found->project->id)->toBe($project->id);
    expect(DB::getQueryLog())->toHaveCount(1);

    $loaded = Task::with(['project', 'assignee', 'creator', 'comments.user', 'tags'])->find($task->id);

    expect($loaded->assignee->id)->toBe($user->id)
        ->and($loaded->creator->id)->toBe($user->id)
        ->and($loaded->comments)->toHaveCount(2)
        ->and($loaded->comments->first()->user->id)->toBe($user->id)
        ->and($loaded->tags->modelKeys())->toBe([$tag->id]);
});

test('status and priority default to todo and medium', function () {
    $project = Project::factory()->create();

    $task = Task::create([
        'project_id' => $project->id,
        'title' => 'Write the docs',
        'creator_id' => $project->owner_id,
    ]);

    expect($task->status)->toBe(TaskStatus::Todo)
        ->and($task->priority)->toBe(TaskPriority::Medium)
        ->and($task->fresh()->status)->toBe(TaskStatus::Todo)
        ->and($task->assignee)->toBeNull();
});

test('incomplete and overdue scopes', function () {
    $project = Project::factory()->create();
    $tasks = Task::factory()->for($project)->recycle($project);

    $todo = $tasks->create();
    $doing = $tasks->doing()->create();
    $tasks->done()->create();
    $overdue = $tasks->overdue()->create();
    $tasks->overdue()->done()->create();
    $tasks->withoutDueDate()->create();

    expect($project->tasks()->incomplete()->count())->toBe(4)
        ->and($project->tasks()->overdue()->pluck('id')->all())->toBe([$overdue->id]);

    $this->travel(30)->days();

    expect($project->tasks()->overdue()->orderBy('id')->pluck('id')->all())
        ->toBe([$todo->id, $doing->id, $overdue->id]);
});

test('soft-deleted tasks leave relationships but stay in the table', function () {
    $project = Project::factory()->create();
    $tag = Tag::factory()->for($project)->create();
    $tasks = Task::factory()->for($project)->recycle($project)->hasAttached($tag);
    $kept = $tasks->create();
    $trashed = $tasks->create();

    $trashed->delete();

    expect($trashed->trashed())->toBeTrue();
    $this->assertSoftDeleted($trashed);

    expect($project->tasks->modelKeys())->toBe([$kept->id])
        ->and($tag->tasks()->count())->toBe(1)
        ->and(Task::onlyTrashed()->pluck('id')->all())->toBe([$trashed->id]);

    $trashed->restore();

    expect($project->tasks()->count())->toBe(2);
});
