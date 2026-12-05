import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { initializeAppearance } from './hooks/useAppearance';

initializeAppearance();

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
});
