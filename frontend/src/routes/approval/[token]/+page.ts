import { links } from '#lib/api/links.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params }) => ({ antrag: await links.freigabe(params.token) });
