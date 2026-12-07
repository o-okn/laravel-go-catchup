<?php

namespace App\Models;

use Carbon\CarbonImmutable;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Support\Carbon;

/**
 * One project's counts for one week, saved by AggregateWeeklyReport so the
 * batch's then callback can send them once every project is counted.
 *
 * @property int $id
 * @property int $project_id
 * @property CarbonImmutable $period_start
 * @property CarbonImmutable $period_end
 * @property int $completed_count
 * @property int $overdue_count
 * @property array<int, array{name: string|null, tasks: int}> $open_by_assignee
 * @property Carbon|null $created_at
 * @property Carbon|null $updated_at
 */
#[Fillable(['project_id', 'period_start', 'period_end', 'completed_count', 'overdue_count', 'open_by_assignee'])]
class WeeklyReport extends Model
{
    /**
     * Get the attributes that should be cast.
     *
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'period_start' => 'datetime',
            'period_end' => 'datetime',
            'open_by_assignee' => 'array',
        ];
    }

    /**
     * @return BelongsTo<Project, $this>
     */
    public function project(): BelongsTo
    {
        return $this->belongsTo(Project::class);
    }
}
