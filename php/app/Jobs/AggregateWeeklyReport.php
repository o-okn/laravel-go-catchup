<?php

namespace App\Jobs;

use App\Enums\TaskStatus;
use App\Models\Project;
use App\Models\User;
use App\Models\WeeklyReport;
use Carbon\CarbonImmutable;
use Illuminate\Bus\Batchable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Queue\Attributes\Backoff;
use Illuminate\Queue\Attributes\Tries;
use Illuminate\Support\Facades\Log;
use Throwable;

#[Tries(3)]
#[Backoff(10, 60)]
class AggregateWeeklyReport implements ShouldQueue
{
    use Batchable, Queueable;

    /**
     * Create a new job instance.
     *
     * The job takes the project's ID rather than the model, so a project
     * deleted while the batch waits is skipped and doesn't fail the batch.
     */
    public function __construct(
        public int $projectId,
        public CarbonImmutable $since,
        public CarbonImmutable $until,
    ) {
        //
    }

    /**
     * Execute the job.
     */
    public function handle(): void
    {
        if ($this->batch()?->cancelled()) {
            return;
        }

        $project = Project::find($this->projectId);
        if ($project === null) {
            return;
        }

        WeeklyReport::updateOrCreate(
            ['project_id' => $project->id, 'period_end' => $this->until],
            [
                'period_start' => $this->since,
                'completed_count' => $project->tasks()
                    ->where('status', TaskStatus::Done)
                    ->where('completed_at', '>=', $this->since)
                    ->where('completed_at', '<', $this->until)
                    ->count(),
                'overdue_count' => $project->tasks()->overdue()->count(),
                'open_by_assignee' => $this->openByAssignee($project),
            ],
        );
    }

    /**
     * Count the open tasks per assignee: the busiest first, the unassigned last.
     *
     * @return array<int, array{name: string|null, tasks: int}>
     */
    private function openByAssignee(Project $project): array
    {
        $rows = $project->tasks()
            ->incomplete()
            ->toBase()
            ->select('assignee_id')
            ->selectRaw('count(*) as tasks')
            ->groupBy('assignee_id')
            ->get();
        [$assigned, $unassigned] = $rows->partition(fn (object $row) => $row->assignee_id !== null);

        $names = User::whereIn('id', $assigned->pluck('assignee_id'))->pluck('name', 'id');

        return $assigned
            ->map(fn (object $row) => ['name' => (string) $names->get($row->assignee_id), 'tasks' => (int) $row->tasks])
            ->sortBy([['tasks', 'desc'], ['name', 'asc']])
            ->concat($unassigned->map(fn (object $row) => ['name' => null, 'tasks' => (int) $row->tasks]))
            ->values()
            ->all();
    }

    /**
     * Handle a job failure: every try failed, so the batch won't call its then
     * callback until the job is retried (queue:retry-batch).
     */
    public function failed(?Throwable $exception): void
    {
        Log::error('The weekly report could not be aggregated.', [
            'project_id' => $this->projectId,
            'batch_id' => $this->batch()?->id,
            'exception' => $exception?->getMessage(),
        ]);
    }
}
