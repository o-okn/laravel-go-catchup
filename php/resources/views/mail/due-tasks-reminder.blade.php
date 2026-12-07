<x-mail::message>
# {{ __('Tasks due within 24 hours') }}

{{ __('Hi :name, these tasks assigned to you are due soon.', ['name' => $assignee->name]) }}

@foreach ($tasks as $task)
- [{{ $task->title }}]({{ route('projects.tasks.show', [$task->project_id, $task->id]) }}) ({{ $task->project->name }}, {{ __('due :date', ['date' => $task->due_at->format('Y-m-d')]) }})
@endforeach

{{ __('Thanks,') }}<br>
{{ config('app.name') }}
</x-mail::message>
