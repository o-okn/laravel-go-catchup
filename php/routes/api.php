<?php

use App\Http\Controllers\Api\ProjectController;
use App\Http\Controllers\Api\TaskController;
use App\Http\Controllers\Api\TokenController;
use Illuminate\Support\Facades\Route;

Route::post('tokens', [TokenController::class, 'store'])
    ->middleware('throttle:6,1')
    ->name('api.tokens.store');

Route::middleware(['auth:sanctum', 'verified', 'throttle:api'])->name('api.')->group(function () {
    Route::delete('tokens/current', [TokenController::class, 'destroy'])->name('tokens.destroy');

    Route::apiResource('projects', ProjectController::class)->only('index');
    Route::apiResource('projects.tasks', TaskController::class)->only(['index', 'store', 'update'])->scoped();
});
