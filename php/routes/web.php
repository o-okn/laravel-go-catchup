<?php

use App\Http\Controllers\AttachmentController;
use App\Http\Controllers\CommentController;
use App\Http\Controllers\ProjectController;
use App\Http\Controllers\ProjectMemberController;
use App\Http\Controllers\TagController;
use App\Http\Controllers\TaskController;
use App\Http\Controllers\TaskTagController;
use Illuminate\Support\Facades\Route;

Route::inertia('/', 'welcome')->name('home');

Route::middleware(['auth', 'verified'])->group(function () {
    Route::inertia('dashboard', 'dashboard')->name('dashboard');

    Route::resource('projects', ProjectController::class);
    Route::resource('projects.members', ProjectMemberController::class)
        ->only(['store', 'destroy'])
        ->scoped();
    Route::resource('projects.tasks', TaskController::class)->scoped();
    Route::resource('projects.tags', TagController::class)
        ->only(['store'])
        ->scoped();
    Route::resource('projects.tasks.comments', CommentController::class)
        ->only(['store', 'destroy'])
        ->scoped();
    Route::resource('projects.tasks.attachments', AttachmentController::class)
        ->only(['store', 'show'])
        ->scoped();
    Route::scopeBindings()->group(function () {
        Route::singleton('projects.tasks.tags', TaskTagController::class)->only(['update']);
    });
});

require __DIR__.'/settings.php';
