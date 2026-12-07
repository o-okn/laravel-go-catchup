<?php

namespace App\Notifications;

use App\Models\Task;
use App\Models\User;
use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Notifications\Messages\MailMessage;
use Illuminate\Notifications\Notification;
use Illuminate\Queue\Attributes\Backoff;
use Illuminate\Queue\Attributes\DeleteWhenMissingModels;
use Illuminate\Queue\Attributes\Tries;

#[Tries(3)]
#[Backoff(10, 60)]
#[DeleteWhenMissingModels]
class TaskAssigned extends Notification implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new notification instance.
     */
    public function __construct(public Task $task)
    {
        //
    }

    /**
     * Get the notification's delivery channels.
     *
     * @return array<int, string>
     */
    public function via(object $notifiable): array
    {
        return ['mail'];
    }

    /**
     * Skip the email when the task was reassigned or trashed while the job waited in the queue.
     */
    public function shouldSend(User $notifiable, string $channel): bool
    {
        return $this->task->assignee_id === $notifiable->id && ! $this->task->trashed();
    }

    /**
     * Get the mail representation of the notification.
     */
    public function toMail(User $notifiable): MailMessage
    {
        $message = (new MailMessage)
            ->subject(__('You were assigned: :title', ['title' => $this->task->title]))
            ->greeting(__('Hi :name,', ['name' => $notifiable->name]))
            ->line(__('You are now the assignee of this task in :project.', ['project' => $this->task->project->name]))
            ->line('**'.e($this->task->title).'**');

        if ($this->task->due_at !== null) {
            $message->line(__('Due :date', ['date' => $this->task->due_at->format('Y-m-d')]));
        }

        return $message->action(__('Open the task'), route('projects.tasks.show', [$this->task->project_id, $this->task->id]));
    }
}
