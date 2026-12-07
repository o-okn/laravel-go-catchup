<?php

namespace App\Jobs;

use App\Models\WeeklyReport;
use App\Notifications\WeeklyReportReady;
use Carbon\CarbonImmutable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;

/**
 * Queues one notification per report, so a failed email is retried on its own
 * (queue:retry) without sending the other owners theirs again.
 */
class DeliverWeeklyReports implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new job instance.
     */
    public function __construct(public CarbonImmutable $until)
    {
        //
    }

    /**
     * Execute the job.
     */
    public function handle(): void
    {
        WeeklyReport::query()
            ->where('period_end', $this->until)
            ->with('project.owner')
            ->orderBy('project_id')
            ->each(function (WeeklyReport $report) {
                $report->project->owner->notify(new WeeklyReportReady($report));
            });
    }
}
