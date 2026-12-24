import type { AntragsLogik } from "#lib/logic/antragsLogik.svelte.ts";

/** Was jedes Formular einer Antragsart bekommt. */
export interface ArtFormularProps<T> {
    /** Der Antrag: Titel, Klasse, Datum und Beschreibung. */
    form: AntragsLogik;
    /** Was nur diese Art abfragt. */
    data: T;
}
