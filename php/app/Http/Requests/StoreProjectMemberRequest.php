<?php

namespace App\Http\Requests;

use App\Models\Project;
use Closure;
use Illuminate\Auth\Access\Response;
use Illuminate\Contracts\Validation\ValidationRule;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;

class StoreProjectMemberRequest extends FormRequest
{
    /**
     * Determine if the user is authorized to make this request.
     */
    public function authorize(): Response
    {
        return Gate::inspect('manageMembers', $this->project());
    }

    /**
     * Get the validation rules that apply to the request.
     *
     * @return array<string, ValidationRule|array<mixed>|string>
     */
    public function rules(): array
    {
        return [
            'email' => [
                'bail',
                'required',
                'string',
                'email',
                'exists:users,email',
                function (string $attribute, mixed $value, Closure $fail) {
                    if ($this->project()->members()->where('email', $value)->exists()) {
                        $fail('That user is already a member of this project.');
                    }
                },
            ],
        ];
    }

    /**
     * Get custom messages for validator errors.
     *
     * @return array<string, string>
     */
    public function messages(): array
    {
        return [
            'email.exists' => 'No user has that email address.',
        ];
    }

    public function project(): Project
    {
        /** @var Project */
        return $this->route('project');
    }
}
