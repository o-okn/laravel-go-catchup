<?php

namespace App\Http\Resources;

use App\Models\Task;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Task
 */
class TaskResource extends JsonResource
{
    /**
     * Transform the resource into an array.
     *
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'project_id' => $this->project_id,
            'title' => $this->title,
            'body' => $this->body,
            'status' => $this->status,
            'priority' => $this->priority,
            'due_at' => $this->due_at,
            'assignee' => $this->whenLoaded('assignee', fn (User $assignee) => UserResource::make($assignee)),
            'created_at' => $this->created_at,
            'updated_at' => $this->updated_at,
        ];
    }
}
