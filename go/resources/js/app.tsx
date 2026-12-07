import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho } from '@laravel/echo-react';

configureEcho({
    broadcaster: 'reverb',
    namespace: false,
});

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
    // An .env without Reverb credentials can't connect, so its pages stay static.
    live: import.meta.env.VITE_REVERB_APP_KEY ? echo() : undefined,
});
