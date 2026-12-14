<?php

namespace App\Http\Requests\Api;

use App\Http\Requests\StoreTaskRequest as WebStoreTaskRequest;
use Illuminate\Auth\Access\Response;
use Illuminate\Support\Facades\Gate;

class StoreTaskRequest extends WebStoreTaskRequest
{
    public const NOT_A_MEMBER = 'You are not a member of this project.';

    /**
     * Determine if the user is authorized to make this request. The web pages
     * hide other people's projects behind a 404; the API answers 403.
     */
    public function authorize(): Response
    {
        return Gate::allows('view', $this->project())
            ? Response::allow()
            : Response::deny(self::NOT_A_MEMBER);
    }
}
