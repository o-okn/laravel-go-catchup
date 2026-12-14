<x-mail::message>
# {{ __('Weekly report: :project', ['project' => $report->project->name]) }}

{{ __('From :since to :until (UTC).', ['since' => $report->period_start->format('Y-m-d H:i'), 'until' => $report->period_end->format('Y-m-d H:i')]) }}

- {{ __('Completed this week: :count', ['count' => $report->completed_count]) }}
- {{ __('Overdue now: :count', ['count' => $report->overdue_count]) }}

## {{ __('Open tasks by assignee') }}

@forelse ($report->open_by_assignee as $line)
- {{ $line['name'] ?? __('Unassigned') }}: {{ $line['tasks'] }}
@empty
{{ __('No open tasks.') }}
@endforelse

<x-mail::button :url="route('projects.show', $report->project_id)">
{{ __('Open the project') }}
</x-mail::button>

{{ __('Thanks,') }}<br>
{{ config('app.name') }}
</x-mail::message>
