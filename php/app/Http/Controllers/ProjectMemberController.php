<?php

namespace App\Http\Controllers;

use App\Enums\ProjectRole;
use App\Http\Requests\StoreProjectMemberRequest;
use App\Models\Project;
use App\Models\User;
use Illuminate\Http\RedirectResponse;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;
use Inertia\Inertia;

class ProjectMemberController extends Controller
{
    /**
     * Add a user to the project, by their email address.
     */
    public function store(StoreProjectMemberRequest $request, Project $project): RedirectResponse
    {
        $user = User::where('email', $request->validated('email'))->firstOrFail();

        $project->members()->attach($user, ['role' => ProjectRole::Member]);

        Inertia::flash('toast', ['type' => 'success', 'message' => __(':name was added to the project.', ['name' => $user->name])]);

        return to_route('projects.show', $project);
    }

    /**
     * Remove a member from the project, unassigning their tasks in it.
     */
    public function destroy(Project $project, User $member): RedirectResponse
    {
        Gate::authorize('removeMember', [$project, $member]);

        DB::transaction(function () use ($project, $member) {
            $project->members()->detach($member);
            $project->tasks()->withTrashed()->where('assignee_id', $member->id)->update(['assignee_id' => null]);
        });

        Inertia::flash('toast', ['type' => 'success', 'message' => __(':name was removed from the project.', ['name' => $member->name])]);

        return to_route('projects.show', $project);
    }
}
