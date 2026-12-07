<?php

use App\Http\Controllers\ProjectController;
use App\Http\Controllers\ProjectMemberController;
use App\Http\Controllers\TaskController;
use Illuminate\Support\Facades\Route;

Route::inertia('/', 'welcome')->name('home');

Route::middleware(['auth', 'verified'])->group(function () {
    Route::inertia('dashboard', 'dashboard')->name('dashboard');

    Route::resource('projects', ProjectController::class);
    Route::resource('projects.members', ProjectMemberController::class)
        ->only(['store', 'destroy'])
        ->scoped();
    Route::resource('projects.tasks', TaskController::class)->scoped();
});

require __DIR__.'/settings.php';
