<?php

use Illuminate\Foundation\Inspiring;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\Schedule;

Artisan::command('inspire', function () {
    $this->comment(Inspiring::quote());
})->purpose('Display an inspiring quote');

Schedule::command('tasks:remind-due')->dailyAt('08:00')->onOneServer();
Schedule::command('reports:weekly')->weeklyOn(1, '08:00')->onOneServer();
Schedule::command('queue:prune-batches')->daily()->onOneServer();
