/**
 * schulstunden.ts – das Stundenraster der Schule: welche Uhrzeiten zu welchen Stunden gehören.
 */

/** Beginn und Ende der 1. bis 12. Stunde. */
const RASTER: [string, string][] = [
    ['08:00', '08:45'],
    ['08:45', '09:30'],
    ['09:55', '10:40'],
    ['10:40', '11:25'],
    ['11:45', '12:30'],
    ['12:30', '13:15'],
    ['14:00', '14:40'],
    ['14:40', '15:20'],
    ['15:25', '16:05'],
    ['16:05', '16:45'],
    ['16:50', '17:30'],
    ['17:30', '18:10'],
];

/** Die Uhrzeiten zu „3“, „1-4“ oder „1./2. Stunde“; null, wenn das keine Stunden sind. */
export function uhrzeitenZu(stunden: string): { von: string; bis: string } | null {
    const treffer = /^(\d+)\.?(?:\s*[-–/]\s*(\d+)\.?)?(?:\s*Stunde)?$/i.exec(stunden.trim());
    const erste = RASTER[Number(treffer?.[1]) - 1];
    const letzte = RASTER[Number(treffer?.[2] ?? treffer?.[1]) - 1];
    return erste && letzte ? { von: erste[0], bis: letzte[1] } : null;
}

const minuten = (uhrzeit: string): number => Number(uhrzeit.slice(0, 2)) * 60 + Number(uhrzeit.slice(3, 5));

/** Uhrzeiten sind meist gerundet: Wer nur so kurz in eine Stunde hineinragt, belegt sie nicht. */
const AM_RAND = 15;

/** Die Stunden, in die eine Zeit fällt, als „3-4“; leer, wenn es keine ist, etwa abends. */
export function stundenZu(von: string, bis: string): string {
    const dauerIn = ([beginn, ende]: [string, string]) =>
        Math.min(minuten(bis), minuten(ende)) - Math.max(minuten(von), minuten(beginn));
    const getroffen = RASTER.flatMap((stunde, i) => (dauerIn(stunde) >= AM_RAND ? [i + 1] : []));
    return [...new Set([getroffen[0], getroffen.at(-1)])].filter(Boolean).join('-');
}
