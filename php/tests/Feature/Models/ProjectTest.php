<?php

use App\Enums\ProjectRole;
use App\Models\Project;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;

uses(RefreshDatabase::class);

test('the project factory makes the owner a member', function () {
    $project = Project::factory()->create();

    expect($project->owner->id)->toBe($project->owner_id)
        ->and($project->members)->toHaveCount(1)
        ->and($project->members->first()->id)->toBe($project->owner_id)
        ->and($project->members->first()->membership->role)->toBe(ProjectRole::Owner);
});

test('project members carry their role', function () {
    $project = Project::factory()->create();
    $member = User::factory()->create();

    $project->members()->attach($member, ['role' => ProjectRole::Member]);

    $joined = $project->members()->whereKey($member->id)->sole();

    expect($joined->membership->role)->toBe(ProjectRole::Member)
        ->and($member->projects->modelKeys())->toBe([$project->id]);
});

test('tags belong to one project', function () {
    $project = Project::factory()->hasTags(2)->create();
    Project::factory()->hasTags(1)->create();

    expect($project->tags)->toHaveCount(2);
});
