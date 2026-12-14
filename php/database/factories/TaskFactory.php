<?php

namespace Database\Factories;

use App\Enums\TaskPriority;
use App\Enums\TaskStatus;
use App\Models\Project;
use App\Models\Task;
use App\Models\User;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Task>
 */
class TaskFactory extends Factory
{
    /**
     * Define the model's default state.
     *
     * @return array<string, mixed>
     */
    public function definition(): array
    {
        return [
            'project_id' => Project::factory(),
            'title' => fake()->sentence(),
            'body' => fake()->paragraph(),
            'priority' => fake()->randomElement(TaskPriority::cases()),
            'due_at' => fake()->dateTimeBetween('+1 hour', '+2 weeks'),
            'creator_id' => User::factory(),
        ];
    }

    public function doing(): static
    {
        return $this->state(fn (array $attributes) => [
            'status' => TaskStatus::Doing,
        ]);
    }

    public function done(): static
    {
        return $this->state(fn (array $attributes) => [
            'status' => TaskStatus::Done,
        ]);
    }

    public function overdue(): static
    {
        return $this->state(fn (array $attributes) => [
            'due_at' => fake()->dateTimeBetween('-1 week', '-1 hour'),
        ]);
    }

    public function withoutDueDate(): static
    {
        return $this->state(fn (array $attributes) => [
            'due_at' => null,
        ]);
    }
}
