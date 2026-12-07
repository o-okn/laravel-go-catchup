<?php

namespace App\Listeners;

use App\Events\TaskAssigned;
use App\Notifications\TaskAssigned as TaskAssignedNotification;

class SendTaskAssignedNotification
{
    /**
     * Handle the event.
     */
    public function handle(TaskAssigned $event): void
    {
        $event->task->assignee?->notify(new TaskAssignedNotification($event->task));
    }
}
