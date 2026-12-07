<?php

namespace App\Policies;

use App\Enums\ProjectRole;
use App\Models\Project;
use App\Models\User;
use Illuminate\Auth\Access\Response;

class ProjectPolicy
{
    /**
     * Determine whether the user can view the model.
     */
    public function view(User $user, Project $project): Response
    {
        return $this->roleIn($project, $user) === null
            ? Response::denyAsNotFound()
            : Response::allow();
    }

    /**
     * Determine whether the user can update the model.
     */
    public function update(User $user, Project $project): Response
    {
        return $this->ownerOnly($user, $project, "Only the project's owner can edit it.");
    }

    /**
     * Determine whether the user can delete the model.
     */
    public function delete(User $user, Project $project): Response
    {
        return $this->ownerOnly($user, $project, "Only the project's owner can delete it.");
    }

    /**
     * Determine whether the user can add or remove the project's members.
     */
    public function manageMembers(User $user, Project $project): Response
    {
        return $this->ownerOnly($user, $project, "Only the project's owner can manage its members.");
    }

    /**
     * Determine whether the user can remove the given member from the project.
     */
    public function removeMember(User $user, Project $project, User $member): Response
    {
        $response = $this->manageMembers($user, $project);

        if ($response->denied()) {
            return $response;
        }

        return $this->roleIn($project, $member) === ProjectRole::Owner
            ? Response::deny("The project's owner can't be removed.")
            : Response::allow();
    }

    private function ownerOnly(User $user, Project $project, string $message): Response
    {
        return match ($this->roleIn($project, $user)) {
            null => Response::denyAsNotFound(),
            ProjectRole::Owner => Response::allow(),
            ProjectRole::Member => Response::deny($message),
        };
    }

    /**
     * The user's role in the project, or null when they aren't a member.
     */
    private function roleIn(Project $project, User $user): ?ProjectRole
    {
        return $project->members()->whereKey($user->id)->first()?->membership->role;
    }
}
