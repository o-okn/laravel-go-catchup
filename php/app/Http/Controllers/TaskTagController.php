<?php

namespace App\Http\Controllers;

use App\Http\Requests\UpdateTaskTagsRequest;
use App\Models\Project;
use App\Models\Task;
use Illuminate\Http\RedirectResponse;
use Inertia\Inertia;

class TaskTagController extends Controller
{
    /**
     * Update the task's tags to exactly the ones picked.
     */
    public function update(UpdateTaskTagsRequest $request, Project $project, Task $task): RedirectResponse
    {
        $task->tags()->sync($request->validated('tag_ids') ?? []);

        Inertia::flash('toast', ['type' => 'success', 'message' => __('Tags saved.')]);

        return to_route('projects.tasks.show', [$project, $task]);
    }
}
