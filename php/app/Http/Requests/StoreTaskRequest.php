<?php

namespace App\Http\Requests;

use App\Enums\TaskPriority;
use App\Enums\TaskStatus;
use App\Models\Project;
use Illuminate\Auth\Access\Response;
use Illuminate\Contracts\Validation\ValidationRule;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\Gate;
use Illuminate\Validation\Rule;
use Illuminate\Validation\Rules\Exists;

class StoreTaskRequest extends FormRequest
{
    /**
     * Determine if the user is authorized to make this request.
     */
    public function authorize(): Response
    {
        return Gate::inspect('view', $this->project());
    }

    /**
     * Get the validation rules that apply to the request.
     *
     * @return array<string, ValidationRule|array<mixed>|string>
     */
    public function rules(): array
    {
        return [
            'title' => ['required', 'string', 'max:255'],
            'body' => ['nullable', 'string', 'max:10000'],
            'status' => ['nullable', Rule::enum(TaskStatus::class)],
            'priority' => ['required', Rule::enum(TaskPriority::class)],
            'due_at' => ['nullable', 'date_format:Y-m-d'],
            'assignee_id' => ['nullable', 'integer', $this->projectMember()],
        ];
    }

    /**
     * Get the error messages for the defined validation rules.
     *
     * @return array<string, string>
     */
    public function messages(): array
    {
        return [
            'assignee_id.exists' => 'The assignee must be a member of this project.',
        ];
    }

    /**
     * The validated input as task attributes. A due date is stored as the last
     * second of that day, so the task becomes overdue once the day has passed.
     *
     * @return array<string, mixed>
     */
    public function taskAttributes(): array
    {
        $attributes = $this->validated();

        if (array_key_exists('status', $attributes) && $attributes['status'] === null) {
            unset($attributes['status']);
        }

        if (array_key_exists('due_at', $attributes) && $attributes['due_at'] !== null) {
            $attributes['due_at'] = Carbon::createFromFormat('Y-m-d', $attributes['due_at'])->setTime(23, 59, 59);
        }

        return $attributes;
    }

    protected function project(): Project
    {
        /** @var Project */
        return $this->route('project');
    }

    protected function projectMember(): Exists
    {
        return Rule::exists('project_user', 'user_id')->where('project_id', $this->project()->id);
    }
}
