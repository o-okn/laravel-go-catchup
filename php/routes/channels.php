<?php

use App\Models\Project;
use App\Models\User;
use Illuminate\Support\Facades\Broadcast;

Broadcast::channel('projects.{project}', function (User $user, Project $project) {
    return $user->can('view', $project);
});
