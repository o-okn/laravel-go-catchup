<?php

use App\Enums\ProjectRole;
use App\Models\Project;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Inertia\Testing\AssertableInertia as Assert;

uses(RefreshDatabase::class);

function addMember(Project $project, User $user): void
{
    $project->members()->attach($user, ['role' => ProjectRole::Member]);
}

test('guests are redirected from projects to the login page', function () {
    $this->get(route('projects.index'))->assertRedirect(route('login'));
});

test('the project list shows only the user\'s projects', function () {
    $user = User::factory()->create();
    $owned = Project::factory()->for($user, 'owner')->create(['name' => 'Owned']);
    $joined = Project::factory()->create(['name' => 'Joined']);
    addMember($joined, $user);
    Project::factory()->create(['name' => "Someone else's"]);

    $this->actingAs($user)
        ->get(route('projects.index'))
        ->assertOk()
        ->assertInertia(fn (Assert $page) => $page
            ->component('projects/index')
            ->has('projects', 2)
            ->where('projects.0.id', $joined->id)
            ->where('projects.0.members_count', 2)
            ->where('projects.1.id', $owned->id));
});

test('users can create a project and become its owner', function () {
    $user = User::factory()->create();

    $this->actingAs($user)
        ->get(route('projects.create'))
        ->assertOk()
        ->assertInertia(fn (Assert $page) => $page->component('projects/create'));

    $response = $this->actingAs($user)->post(route('projects.store'), [
        'name' => 'Launch',
        'description' => 'Ship the first release.',
    ]);

    $project = Project::where('name', 'Launch')->sole();
    $response->assertRedirect(route('projects.show', $project));

    expect($project->owner_id)->toBe($user->id)
        ->and($project->description)->toBe('Ship the first release.');
    $this->assertDatabaseHas('project_user', [
        'project_id' => $project->id,
        'user_id' => $user->id,
        'role' => ProjectRole::Owner,
    ]);
});

test('a project needs a name', function (string $name) {
    $user = User::factory()->create();

    $this->actingAs($user)
        ->from(route('projects.create'))
        ->post(route('projects.store'), ['name' => $name])
        ->assertRedirect(route('projects.create'))
        ->assertSessionHasErrors('name');

    $this->assertDatabaseCount('projects', 0);
})->with(['empty' => '', 'too long' => str_repeat('a', 256)]);

test('members can view a project but not change it', function () {
    $project = Project::factory()->create();
    $member = User::factory()->create();
    addMember($project, $member);

    $this->actingAs($member)
        ->get(route('projects.show', $project))
        ->assertOk()
        ->assertInertia(fn (Assert $page) => $page
            ->component('projects/show')
            ->where('project.id', $project->id)
            ->where('members.0.id', $project->owner_id)
            ->where('members.0.membership.role', ProjectRole::Owner->value)
            ->where('members.1.id', $member->id)
            ->missing('members.0.password')
            ->where('can', ['update' => false, 'delete' => false, 'manageMembers' => false]));

    $this->actingAs($member)->get(route('projects.edit', $project))->assertForbidden();
    $this->actingAs($member)->put(route('projects.update', $project), ['name' => 'Renamed'])->assertForbidden();
    $this->actingAs($member)->delete(route('projects.destroy', $project))->assertForbidden();

    expect($project->fresh()->name)->toBe($project->name);
});

test('outsiders cannot see a project', function () {
    $project = Project::factory()->create();
    $outsider = User::factory()->create();

    $this->actingAs($outsider)->get(route('projects.show', $project))->assertNotFound();
    $this->actingAs($outsider)->get(route('projects.edit', $project))->assertNotFound();
    $this->actingAs($outsider)->put(route('projects.update', $project), ['name' => 'Renamed'])->assertNotFound();
    $this->actingAs($outsider)->delete(route('projects.destroy', $project))->assertNotFound();

    $this->assertModelExists($project);
});

test('the owner can edit a project', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();

    $this->actingAs($owner)
        ->get(route('projects.show', $project))
        ->assertInertia(fn (Assert $page) => $page
            ->where('can', ['update' => true, 'delete' => true, 'manageMembers' => true]));

    $this->actingAs($owner)
        ->get(route('projects.edit', $project))
        ->assertOk()
        ->assertInertia(fn (Assert $page) => $page
            ->component('projects/edit')
            ->where('project.name', $project->name));

    $this->actingAs($owner)
        ->put(route('projects.update', $project), ['name' => 'Renamed', 'description' => ''])
        ->assertRedirect(route('projects.show', $project));

    $project->refresh();
    expect($project->name)->toBe('Renamed')
        ->and($project->description)->toBeNull();
});

test('updating a project validates the name', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();

    $this->actingAs($owner)
        ->from(route('projects.edit', $project))
        ->put(route('projects.update', $project), ['name' => ''])
        ->assertRedirect(route('projects.edit', $project))
        ->assertSessionHasErrors('name');

    expect($project->fresh()->name)->toBe($project->name);
});

test('the owner can delete a project', function () {
    $owner = User::factory()->create();
    $project = Project::factory()->for($owner, 'owner')->create();

    $this->actingAs($owner)
        ->delete(route('projects.destroy', $project))
        ->assertRedirect(route('projects.index'));

    $this->assertModelMissing($project);
    $this->assertDatabaseMissing('project_user', ['project_id' => $project->id]);
});
