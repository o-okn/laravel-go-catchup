<?php

namespace App\Console\Commands;

use App\Models\Task;
use App\Notifications\DueTasksReminder;
use Illuminate\Console\Attributes\Description;
use Illuminate\Console\Attributes\Signature;
use Illuminate\Console\Command;

#[Signature('tasks:remind-due')]
#[Description('Email each assignee their tasks due within 24 hours')]
class RemindDueTasks extends Command
{
    /**
     * Execute the console command.
     */
    public function handle(): int
    {
        $now = now();

        $tasks = Task::query()
            ->incomplete()
            ->whereNotNull('assignee_id')
            ->where('due_at', '>', $now)
            ->where('due_at', '<=', $now->copy()->addDay())
            ->with(['assignee', 'project'])
            ->orderBy('due_at')
            ->orderBy('id')
            ->get();

        $byAssignee = $tasks->groupBy('assignee_id');

        foreach ($byAssignee as $assigneeTasks) {
            $assigneeTasks->first()->assignee->notify(new DueTasksReminder($assigneeTasks));
        }

        $this->info("Queued reminders to {$byAssignee->count()} assignees about {$tasks->count()} tasks.");

        return self::SUCCESS;
    }
}
