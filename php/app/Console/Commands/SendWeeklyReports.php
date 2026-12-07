<?php

namespace App\Console\Commands;

use App\Jobs\AggregateWeeklyReport;
use App\Jobs\DeliverWeeklyReports;
use App\Models\Project;
use Illuminate\Console\Attributes\Description;
use Illuminate\Console\Attributes\Signature;
use Illuminate\Console\Command;
use Illuminate\Support\Facades\Bus;

#[Signature('reports:weekly')]
#[Description("Email each project's owner a report of the past week")]
class SendWeeklyReports extends Command
{
    /**
     * Execute the console command.
     *
     * Each project is counted by its own job in one batch, so the projects
     * are counted in parallel on the workers. The then callback runs once
     * every job has succeeded, which is when the reports can go out.
     */
    public function handle(): int
    {
        $until = now()->toImmutable()->startOfDay();
        $since = $until->subWeek();

        $jobs = Project::query()
            ->orderBy('id')
            ->pluck('id')
            ->map(fn (int $id) => new AggregateWeeklyReport($id, $since, $until));

        $batch = Bus::batch($jobs)
            ->name("Weekly report until {$until->toDateString()}")
            ->allowFailures()
            ->then(static function () use ($until) {
                DeliverWeeklyReports::dispatch($until);
            })
            ->dispatch();

        $this->info("Dispatched the weekly report until {$until->toDateString()} as batch {$batch->id}.");

        return self::SUCCESS;
    }
}
