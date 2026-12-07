<?php

use App\Models\Project;
use App\Models\Task;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;

uses(RefreshDatabase::class);

test('the seeders build projects for the test user', function () {
    $this->seed();

    $user = User::where('email', 'test@example.com')->with('projects')->sole();

    expect($user->projects)->toHaveCount(2);

    Project::withCount('tasks')->with(['members', 'tags'])->get()->each(function (Project $project) {
        expect($project->members)->toHaveCount(4)
            ->and($project->tags)->toHaveCount(3)
            ->and($project->tasks_count)->toBe(12);
    });

    expect(Task::overdue()->exists())->toBeTrue();
});
