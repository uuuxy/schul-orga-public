/**
 * upload.ts – welche Dateien an einen Antrag dürfen: Art und Größe wie auf dem Server
 * (backend/internal/api/uploads/hochladen.go), höchstens fünf je Antrag.
 */
export const MAX_ANHAENGE = 5;
const MAX_MB = 10;

/** Die alten Office-Formate (doc, xls, ppt) weist der Server ab: Er erkennt sie nicht sicher. */
const TYPEN = [
    'image/jpeg',
    'image/png',
    'image/gif',
    'image/webp',
    'application/pdf',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
    'application/vnd.openxmlformats-officedocument.presentationml.presentation',
    'text/plain',
    'application/zip',
];
/** Bei diesen kennt der Browser den Typ nicht immer: Er fragt den Computer, und der weiß es ohne Office nicht. */
const ENDUNGEN = ['.docx', '.xlsx', '.pptx', '.zip'];

/** Für das Dateifeld. Mit den Bildtypen wandelt ein iPhone seine Fotos selbst in JPEG um. */
export const ACCEPT = [...TYPEN, ...ENDUNGEN].join(',');

/** Was dagegen spricht, die Datei anzuhängen, sonst nichts. */
function einwand({ name, type, size }: File): string {
    if (!TYPEN.includes(type) && !ENDUNGEN.some((e) => name.toLowerCase().endsWith(e))) {
        return `„${name}“ geht nicht: Erlaubt sind PDF, Bilder, Text und Office-Dateien (docx, xlsx, pptx).`;
    }
    if (size > MAX_MB * 1024 * 1024) return `„${name}“ ist zu groß, höchstens ${MAX_MB} MB.`;
    return '';
}

/** Nimmt die neuen Dateien zu den gewählten dazu, bis zu platz Stück; meldung sagt, was nicht ging. */
export function dateienDazu(gewaehlt: File[], neue: File[], platz: number): { dateien: File[]; meldung: string } {
    const dateien = [...gewaehlt];
    let meldung = '';
    for (const datei of neue) {
        if (dateien.some((d) => d.name === datei.name && d.size === datei.size)) continue;
        if (dateien.length >= platz) return { dateien, meldung: `Höchstens ${MAX_ANHAENGE} Anhänge je Antrag.` };
        const grund = einwand(datei);
        if (grund) meldung = grund;
        else dateien.push(datei);
    }
    return { dateien, meldung };
}
