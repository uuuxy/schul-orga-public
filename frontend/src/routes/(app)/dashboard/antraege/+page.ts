/**
 * /dashboard/antraege – alte Adresse. Seit Schritt 2 (docs/ERLEDIGT.md) ist die
 * Antragsliste der Reiter „Alle" auf /dashboard; Lesezeichen führen dorthin.
 */
import { redirect } from '@sveltejs/kit';
import type { PageLoad } from './$types';

export const load: PageLoad = ({ url }) => {
    const ziel = new URLSearchParams(url.searchParams);
    ziel.set('reiter', 'alle');
    redirect(307, `/dashboard?${ziel.toString()}`);
};
