import { redirect } from '@sveltejs/kit';

// Die frühere Adresse der Einstellungen führt auf die heutige.
export function load() {
    redirect(301, '/dashboard/einstellungen');
}
