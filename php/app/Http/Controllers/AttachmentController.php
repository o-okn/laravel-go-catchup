<?php

namespace App\Http\Controllers;

use App\Http\Requests\StoreAttachmentRequest;
use App\Models\Attachment;
use App\Models\Project;
use App\Models\Task;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Facades\Storage;
use Inertia\Inertia;
use Symfony\Component\HttpFoundation\StreamedResponse;
use Throwable;

class AttachmentController extends Controller
{
    /**
     * Store a newly created resource in storage.
     */
    public function store(StoreAttachmentRequest $request, Project $project, Task $task): RedirectResponse
    {
        /** @var UploadedFile $file */
        $file = $request->file('file');
        $path = $file->store('attachments');

        if ($path === false) {
            abort(500, 'The file could not be stored.');
        }

        try {
            $task->attachments()->create([
                'user_id' => $request->user()->id,
                'name' => $file->getClientOriginalName(),
                'path' => $path,
                'mime_type' => $file->getMimeType(),
                'size' => $file->getSize(),
            ]);
        } catch (Throwable $e) {
            Storage::delete($path);

            throw $e;
        }

        Inertia::flash('toast', ['type' => 'success', 'message' => __('File attached.')]);

        return to_route('projects.tasks.show', [$project, $task]);
    }

    /**
     * Download the specified resource.
     */
    public function show(Project $project, Task $task, Attachment $attachment): StreamedResponse
    {
        Gate::authorize('view', $project);

        return Storage::download($attachment->path, $attachment->name);
    }
}
