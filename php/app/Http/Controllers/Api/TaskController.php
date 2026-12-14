<?php

namespace App\Http\Controllers\Api;

use App\Events\TaskAssigned;
use App\Events\TaskStatusChanged;
use App\Http\Controllers\Controller;
use App\Http\Requests\Api\StoreTaskRequest;
use App\Http\Requests\Api\UpdateTaskRequest;
use App\Http\Resources\TaskCollection;
use App\Http\Resources\TaskResource;
use App\Models\Project;
use App\Models\Task;
use Illuminate\Support\Facades\Gate;

class TaskController extends Controller
{
    /**
     * The project's tasks, newest first, 15 to a page.
     */
    public function index(Project $project): TaskCollection
    {
        abort_if(Gate::denies('view', $project), 403, StoreTaskRequest::NOT_A_MEMBER);

        return new TaskCollection(
            $project->tasks()->with('assignee')->orderByDesc('id')->paginate(15),
        );
    }

    /**
     * Store a newly created task. The response is a 201, because the
     * resource wraps a model that was just created.
     */
    public function store(StoreTaskRequest $request, Project $project): TaskResource
    {
        $task = $project->tasks()->create([
            ...$request->taskAttributes(),
            'creator_id' => $request->user()->id,
        ]);

        TaskAssigned::dispatchIf($task->assignee_id !== null, $task);

        return TaskResource::make($task->load('assignee'));
    }

    /**
     * Update the fields the request sent.
     */
    public function update(UpdateTaskRequest $request, Project $project, Task $task): TaskResource
    {
        $task->update($request->taskAttributes());

        TaskAssigned::dispatchIf($task->wasChanged('assignee_id') && $task->assignee_id !== null, $task);

        if ($task->wasChanged('status')) {
            broadcast(new TaskStatusChanged($task))->toOthers();
        }

        return TaskResource::make($task->load('assignee'));
    }
}
