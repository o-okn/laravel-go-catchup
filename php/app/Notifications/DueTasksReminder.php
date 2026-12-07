<?php

namespace App\Notifications;

use App\Models\Task;
use App\Models\User;
use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Notifications\Messages\MailMessage;
use Illuminate\Notifications\Notification;
use Illuminate\Queue\Attributes\Backoff;
use Illuminate\Queue\Attributes\DeleteWhenMissingModels;
use Illuminate\Queue\Attributes\Tries;

#[Tries(3)]
#[Backoff(10, 60)]
#[DeleteWhenMissingModels]
class DueTasksReminder extends Notification implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new notification instance.
     *
     * @param  Collection<int, Task>  $tasks  The assignee's tasks, with their projects loaded.
     */
    public function __construct(public Collection $tasks)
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
     * Skip the email when every task was deleted while the job waited in the queue.
     */
    public function shouldSend(User $notifiable, string $channel): bool
    {
        return $this->tasks->isNotEmpty();
    }

    /**
     * Get the mail representation of the notification.
     */
    public function toMail(User $notifiable): MailMessage
    {
        return (new MailMessage)
            ->subject(__('Tasks due within 24 hours'))
            ->markdown('mail.due-tasks-reminder', [
                'assignee' => $notifiable,
                'tasks' => $this->tasks,
            ]);
    }
}
