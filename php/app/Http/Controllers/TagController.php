<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreTagRequest;
use App\Models\Project;
use Illuminate\Http\RedirectResponse;
use Inertia\Inertia;

class TagController extends Controller
{
    /**
     * Store a newly created resource in storage. The tag form sits on the task
     * page, so this goes back there rather than to a tag list.
     */
    public function store(StoreTagRequest $request, Project $project): RedirectResponse
    {
        $project->tags()->create($request->validated());

        Inertia::flash('toast', ['type' => 'success', 'message' => __('Tag created.')]);

        return back();
    }
}
