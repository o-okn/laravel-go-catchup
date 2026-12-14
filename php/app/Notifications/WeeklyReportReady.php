<?php

namespace App\Notifications;

use App\Models\User;
use App\Models\WeeklyReport;
use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Notifications\Messages\MailMessage;
use Illuminate\Notifications\Notification;
use Illuminate\Queue\Attributes\Backoff;
use Illuminate\Queue\Attributes\DeleteWhenMissingModels;
use Illuminate\Queue\Attributes\Tries;
use Illuminate\Support\Facades\Log;
use Throwable;

#[Tries(3)]
#[Backoff(10, 60)]
#[DeleteWhenMissingModels]
class WeeklyReportReady extends Notification implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new notification instance.
     */
    public function __construct(public WeeklyReport $report)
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
     * Get the mail representation of the notification.
     */
    public function toMail(User $notifiable): MailMessage
    {
        $this->report->loadMissing('project');

        return (new MailMessage)
            ->subject(__('Weekly report: :project', ['project' => $this->report->project->name]))
            ->markdown('mail.weekly-report', ['report' => $this->report]);
    }

    /**
     * Handle a notification failure: every try failed, so the job waits in
     * failed_jobs for queue:retry.
     */
    public function failed(?Throwable $exception): void
    {
        Log::error('The weekly report could not be sent.', [
            'weekly_report_id' => $this->report->id,
            'project_id' => $this->report->project_id,
            'exception' => $exception?->getMessage(),
        ]);
    }
}
