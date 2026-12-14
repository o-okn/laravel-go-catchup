<?php

namespace App\Http\Requests;

use App\Models\Project;
use Illuminate\Auth\Access\Response;
use Illuminate\Contracts\Validation\ValidationRule;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;
use Illuminate\Validation\Rule;

class UpdateTaskTagsRequest extends FormRequest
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
            'tag_ids' => ['bail', 'nullable', 'array', 'max:20'],
            'tag_ids.*' => [
                'bail',
                'integer',
                'distinct',
                Rule::exists('tags', 'id')->where('project_id', $this->project()->id),
            ],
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
            'tag_ids.*.exists' => 'Pick tags from this project.',
        ];
    }

    protected function project(): Project
    {
        /** @var Project */
        return $this->route('project');
    }
}
