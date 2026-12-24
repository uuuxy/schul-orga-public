/**
 * klassen.ts – Klassen als Text und als Liste: Im Klassenfeld (KlassenFeld) und am Antrag stehen
 * sie mit Komma getrennt („7G, 8R“).
 */
/** So schickt es das Formular der Veranstaltung ohne Klasse (Backend: domain.KlasseGanzeSchule). */
export const GANZE_SCHULE = 'Schulveranstaltung';

export function klassenListe(text: string): string[] {
    return text
        .split(',')
        .map((k) => k.trim())
        .filter(Boolean);
}

/** Zum Anzeigen: „7a,7b“ wird „7a, 7b“, ohne bestimmte Klasse „ganze Schule“. */
export function klassenText(klassen: string | undefined): string {
    const liste = klassenListe(klassen ?? '');
    return liste.length === 1 && liste[0] === GANZE_SCHULE ? 'ganze Schule' : liste.join(', ');
}
