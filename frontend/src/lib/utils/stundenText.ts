/**
 * stundenText.ts – Schulstunden und Uhrzeiten eines Antrags als Text. Die Formulare fragen sie auf
 * zwei Arten ab: frei („1-4“, mit Uhrzeiten) oder als Wahl zwischen einer Stunde und von–bis.
 */

export interface Stundenwahl {
    is_single_hour: boolean;
    single_hour: string;
    start_hour: string;
    end_hour: string;
}

/** „3“ wird „3. Stunde“, „1-4“ und „1.-4.“ werden „1.–4. Stunde“; was keine Zahl ist, bleibt. */
export function stundenText(eingabe: string | undefined): string {
    const text = (eingabe ?? '').trim();
    const treffer = /^(\d+)\.?(?:\s*[-–]\s*(\d+)\.?)?$/.exec(text);
    if (!treffer) return text;
    const [, von, bis] = treffer;
    return bis && bis !== von ? `${von}.–${bis}. Stunde` : `${von}. Stunde`;
}

export const wahlText = (s: Stundenwahl): string =>
    stundenText(s.is_single_hour ? s.single_hour : [s.start_hour, s.end_hour].filter(Boolean).join('-'));

/** „1.–4. Stunde, 08:00–11:25 Uhr“ */
export function zeitText(stunden: string | undefined, von?: string, bis?: string): string {
    return [stundenText(stunden), von && bis ? `${von}–${bis} Uhr` : ''].filter(Boolean).join(', ');
}
