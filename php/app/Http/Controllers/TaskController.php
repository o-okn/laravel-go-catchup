<?php

namespace App\Http\Controllers;

use App\Enums\TaskStatus;
use App\Events\TaskAssigned;
use App\Events\TaskStatusChanged;
use App\Http\Requests\StoreTaskRequest;
use App\Http\Requests\UpdateTaskRequest;
use App\Models\Project;
use App\Models\Task;
use App\Models\User;
use Illuminate\Broadcasting\PrivateChannel;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Database\Eloquent\Relations\BelongsToMany;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Gate;
use Inertia\Inertia;
use Inertia\Response;

class TaskController extends Controller
{
    /**
     * Display a listing of the resource.
     */
    public function index(Request $request, Project $project): Response
    {
        Gate::authorize('view', $project);

        $filters = [
            'status' => $request->enum('status', TaskStatus::class),
            'assignee' => $request->integer('assignee') ?: null,
            'overdue' => $request->boolean('overdue'),
            'sort' => in_array($request->query('sort'), ['due_at', 'priority'], true) ? $request->query('sort') : '',
        ];

        $tasks = $project->tasks()
            ->with(['assignee', 'tags' => fn (BelongsToMany $query) => $query->orderBy('name')->orderBy('tags.id')])
            ->withCount('comments')
            ->when($filters['status'], fn (Builder $query, TaskStatus $status) => $query->where('status', $status))
            ->when($filters['assignee'], fn (Builder $query, int $assignee) => $query->where('assignee_id', $assignee))
            ->when($filters['overdue'], fn (Builder $query) => $query->overdue())
            ->tap(fn (Builder $query) => match ($filters['sort']) {
                'due_at' => $query->orderBy('due_at')->orderBy('id'),
                'priority' => $query->orderByDesc('priority')->orderBy('id'),
                default => $query->orderByDesc('id'),
            })
            ->paginate(15)
            ->withQueryString();

        return Inertia::render('tasks/index', [
            'project' => $project,
            'tasks' => Inertia::live($tasks, TaskStatusChanged::class, new PrivateChannel("projects.{$project->id}")),
            'members' => $this->membersOf($project),
            'filters' => $filters,
        ]);
    }

    /**
     * Show the form for creating a new resource.
     */
    public function create(Project $project): Response
    {
        Gate::authorize('view', $project);

        return Inertia::render('tasks/create', [
            'project' => $project,
            'members' => $this->membersOf($project),
        ]);
    }

    /**
     * Store a newly created resource in storage.
     */
    public function store(StoreTaskRequest $request, Project $project): RedirectResponse
    {
        $task = $project->tasks()->create([
            ...$request->taskAttributes(),
            'creator_id' => $request->user()->id,
        ]);

        TaskAssigned::dispatchIf($task->assignee_id !== null, $task);

        Inertia::flash('toast', ['type' => 'success', 'message' => __('Task created.')]);

        return to_route('projects.tasks.show', [$project, $task]);
    }

    /**
     * Display the specified resource.
     */
    public function show(Project $project, Task $task): Response
    {
        Gate::authorize('view', $project);

        return Inertia::render('tasks/show', [
            'project' => $project,
            'task' => Inertia::live($task->load([
                'assignee',
                'creator',
                'tags' => fn (BelongsToMany $query) => $query->orderBy('name')->orderBy('tags.id'),
                'comments' => fn (HasMany $query) => $query->with('user')->oldest()->orderBy('id'),
                'attachments' => fn (HasMany $query) => $query->with('user')->oldest()->orderBy('id'),
            ]), new TaskStatusChanged($task)),
            'tags' => $project->tags()->orderBy('name')->orderBy('id')->get(),
        ]);
    }

    /**
     * Show the form for editing the specified resource.
     */
    public function edit(Project $project, Task $task): Response
    {
        Gate::authorize('view', $project);

        return Inertia::render('tasks/edit', [
            'project' => $project,
            'task' => $task,
            'members' => $this->membersOf($project),
        ]);
    }

    /**
     * Update the specified resource in storage.
     */
    public function update(UpdateTaskRequest $request, Project $project, Task $task): RedirectResponse
    {
        $task->update($request->taskAttributes());

        TaskAssigned::dispatchIf($task->wasChanged('assignee_id') && $task->assignee_id !== null, $task);

        if ($task->wasChanged('status')) {
            broadcast(new TaskStatusChanged($task))->toOthers();
        }

        Inertia::flash('toast', ['type' => 'success', 'message' => __('Task updated.')]);

        return to_route('projects.tasks.show', [$project, $task]);
    }

    /**
     * Remove the specified resource from storage.
     */
    public function destroy(Project $project, Task $task): RedirectResponse
    {
        Gate::authorize('view', $project);

        $task->delete();

        Inertia::flash('toast', ['type' => 'success', 'message' => __('Task deleted.')]);

        return to_route('projects.tasks.index', $project);
    }

    /**
     * The project's members, for the assignee choices.
     *
     * @return Collection<int, User>
     */
    private function membersOf(Project $project): Collection
    {
        return $project->members()->orderBy('name')->orderBy('users.id')->get();
    }
}
