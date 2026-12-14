<?php

namespace Database\Factories;

use App\Enums\ProjectRole;
use App\Models\Project;
use App\Models\User;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Project>
 */
class ProjectFactory extends Factory
{
    /**
     * Define the model's default state.
     *
     * @return array<string, mixed>
     */
    public function definition(): array
    {
        return [
            'name' => fake()->company(),
            'description' => fake()->sentence(),
            'owner_id' => User::factory(),
        ];
    }

    /**
     * Make the owner the project's first member, as owner.
     */
    public function configure(): static
    {
        return $this->afterCreating(function (Project $project) {
            $project->members()->attach($project->owner_id, ['role' => ProjectRole::Owner]);
        });
    }
}
