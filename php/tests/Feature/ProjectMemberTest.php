<?php

use App\Enums\ProjectRole;
use App\Models\Project;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;

uses(RefreshDatabase::class);

test('the owner can add a member by email', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $newcomer = User::factory()->create();

    $this->actingAs($owner)
        ->post(route('projects.members.store', $project), ['email' => $newcomer->email])
        ->assertRedirect(route('projects.show', $project));

    $this->assertDatabaseHas('project_user', [
        'project_id' => $project->id,
        'user_id' => $newcomer->id,
        'role' => ProjectRole::Member,
    ]);
});

test('adding a member validates the email', function (string $email) {
    $owner = User::factory()->create(['email' => 'owner@example.com']);
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create(['email' => 'member@example.com']);
    addMember($project, $member);

    $this->actingAs($owner)
        ->from(route('projects.show', $project))
        ->post(route('projects.members.store', $project), ['email' => $email])
        ->assertRedirect(route('projects.show', $project))
        ->assertSessionHasErrors('email');

    $this->assertDatabaseCount('project_user', 2);
})->with([
    'empty' => '',
    'not an email' => 'not-an-email',
    'no such user' => 'nobody@example.com',
    'already a member' => 'member@example.com',
    'the owner' => 'owner@example.com',
]);

test('members cannot manage members', function () {
    $project = Project::factory()->create();
    $member = User::factory()->create();
    $other = User::factory()->create();
    addMember($project, $member);
    addMember($project, $other);
    $newcomer = User::factory()->create();

    $this->actingAs($member)
        ->post(route('projects.members.store', $project), ['email' => $newcomer->email])
        ->assertForbidden();
    $this->actingAs($member)
        ->delete(route('projects.members.destroy', [$project, $other]))
        ->assertForbidden();

    $this->assertDatabaseMissing('project_user', ['project_id' => $project->id, 'user_id' => $newcomer->id]);
    $this->assertDatabaseHas('project_user', ['project_id' => $project->id, 'user_id' => $other->id]);
});

test('outsiders cannot manage members', function () {
    $project = Project::factory()->create();
    $member = User::factory()->create();
    addMember($project, $member);
    $outsider = User::factory()->create();

    $this->actingAs($outsider)
        ->post(route('projects.members.store', $project), ['email' => $outsider->email])
        ->assertNotFound();
    $this->actingAs($outsider)
        ->delete(route('projects.members.destroy', [$project, $member]))
        ->assertNotFound();

    $this->assertDatabaseMissing('project_user', ['project_id' => $project->id, 'user_id' => $outsider->id]);
    $this->assertDatabaseHas('project_user', ['project_id' => $project->id, 'user_id' => $member->id]);
});

test('the owner can remove a member but not themselves', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $member = User::factory()->create();
    addMember($project, $member);

    $this->actingAs($owner)
        ->delete(route('projects.members.destroy', [$project, $member]))
        ->assertRedirect(route('projects.show', $project));
    $this->assertDatabaseMissing('project_user', ['project_id' => $project->id, 'user_id' => $member->id]);

    $this->actingAs($owner)
        ->delete(route('projects.members.destroy', [$project, $owner]))
        ->assertForbidden();
    $this->assertDatabaseHas('project_user', ['project_id' => $project->id, 'user_id' => $owner->id]);
});

test('removing someone outside the project is not found', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();
    $stranger = User::factory()->create();

    $this->actingAs($owner)
        ->delete(route('projects.members.destroy', [$project, $stranger]))
        ->assertNotFound();
});
