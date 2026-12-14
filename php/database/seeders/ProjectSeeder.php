<?php

namespace Database\Seeders;

use App\Enums\ProjectRole;
use App\Enums\TaskStatus;
use App\Models\Comment;
use App\Models\Project;
use App\Models\Tag;
use App\Models\Task;
use App\Models\User;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Database\Eloquent\Factories\Sequence;
use Illuminate\Database\Seeder;
use Illuminate\Support\Collection as SupportCollection;

class ProjectSeeder extends Seeder
{
    /**
     * Give the test user two projects, each with three more members, tags,
     * and tasks in every status, some overdue and some unassigned.
     */
    public function run(): void
    {
        $owner = User::where('email', 'test@example.com')->firstOrFail();
        $members = User::factory(3)->create();
        $team = collect([$owner])->concat($members);

        Project::factory(2)
            ->for($owner, 'owner')
            ->create()
            ->each(fn (Project $project) => $this->seedProject($project, $members, $team));
    }

    /**
     * @param  Collection<int, User>  $members
     * @param  SupportCollection<int, User>  $team
     */
    private function seedProject(Project $project, Collection $members, SupportCollection $team): void
    {
        $project->members()->attach(
            $members->mapWithKeys(fn (User $member) => [$member->id => ['role' => ProjectRole::Member]]),
        );

        $tags = Tag::factory(3)->for($project)->create();

        $tasks = Task::factory(12)
            ->for($project)
            ->recycle($team)
            ->state(new Sequence(fn (Sequence $sequence) => [
                'status' => [TaskStatus::Todo, TaskStatus::Doing, TaskStatus::Done][$sequence->index % 3],
                'assignee_id' => $sequence->index % 4 === 3 ? null : $team[$sequence->index % $team->count()]->id,
                'due_at' => $sequence->index % 5 === 0
                    ? fake()->dateTimeBetween('-1 week', '-1 hour')
                    : fake()->dateTimeBetween('+1 hour', '+2 weeks'),
            ]))
            ->create();

        $tasks->each(function (Task $task, int $i) use ($tags, $team) {
            $task->tags()->attach($tags[$i % $tags->count()]);

            Comment::factory($i % 3)
                ->for($task)
                ->recycle($team)
                ->create();
        });
    }
}
