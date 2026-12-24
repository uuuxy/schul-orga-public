/**
 * feldpruefung.svelte.ts – Pflichtfelder und Formate meldet das Feld selbst, nicht die
 * Sprechblase des Browsers, und zwar alle auf einmal (docs/ERLEDIGT.md, Schritt 9).
 *
 * Geprüft wird weiter mit den Mitteln des Browsers: required, pattern, type="date" und
 * setCustomValidity (Zweig im Klassenfeld). Das Formular hat novalidate; beim Absenden ruft
 * formularPruefen checkValidity(), und jedes ungültige Feld bekommt das Ereignis „invalid“.
 * Feldpruefung fängt es (FormFieldWrapper, M3Checkbox), zeigt die Meldung am Feld und prüft
 * danach jede Änderung nach: Der Fehler erscheint beim Absenden und geht, sobald es stimmt.
 */
import { tick } from "svelte";

type Feld = HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement;

/** Was das Eingabeelement für Screenreader braucht, solange sein Fehler sichtbar ist. */
export interface FehlerAria {
    "aria-invalid": boolean;
    "aria-describedby": string | undefined;
}

/** Die Meldung am Feld zu seiner Prüfung im Browser, leer, wenn es stimmt. */
export function meldungFuer(feld: Feld, musterMeldung?: string): string {
    const pruefung = feld.validity;
    if (pruefung.valid) return "";
    if (pruefung.customError) return feld.validationMessage;
    // Vor „fehlt“: Ein halb getipptes Datum hat noch keinen Wert, fehlt aber nicht.
    if (pruefung.badInput) return feld.type === "date" ? "Bitte ein vollständiges Datum eingeben." : "Ungültige Eingabe.";
    if (pruefung.valueMissing) return feld.type === "checkbox" ? "Bitte bestätigen." : "Bitte ausfüllen.";
    if (pruefung.typeMismatch && feld.type === "email") return "Bitte eine gültige E-Mail-Adresse eingeben.";
    if (pruefung.patternMismatch && musterMeldung) return musterMeldung;
    return feld.validationMessage;
}

/** Hält die Meldung eines Feldes. ungueltig hängt am Feld oder, als capture, an seiner Hülle. */
export class Feldpruefung {
    meldung = $state("");
    #feld: Feld | null = null;
    #musterMeldung: () => string | undefined;

    constructor(musterMeldung: () => string | undefined = () => undefined) {
        this.#musterMeldung = musterMeldung;
    }

    ungueltig = (e: Event): void => {
        e.preventDefault(); // nie die Sprechblase
        this.#feld = e.target as Feld;
        this.meldung = meldungFuer(this.#feld, this.#musterMeldung());
    };

    /** Nach jeder Änderung, auch einer vom Programm gesetzten; erst ab dem ersten Absenden. Mit
     *  tick, damit setCustomValidity aus einem Effekt (Klassenfeld) schon gelaufen ist. */
    nachpruefen(): void {
        const feld = this.#feld;
        if (!feld) return;
        void tick().then(() => {
            this.meldung = meldungFuer(feld, this.#musterMeldung());
        });
    }
}

/** Ein Feld in die Mitte holen und den Fokus hineinsetzen, für Fehler am Feld und vom Server. */
export function feldZeigen(feld: HTMLElement): void {
    feld.scrollIntoView({ behavior: "smooth", block: "center" });
    feld.focus({ preventScroll: true });
}

/**
 * Prüft das Formular wie der Browser beim Absenden, aber ohne Sprechblase: Jedes ungültige Feld
 * zeigt seine Meldung, der Blick geht zum ersten. true, wenn alles stimmt.
 */
export function formularPruefen(formular: HTMLFormElement): boolean {
    if (formular.checkValidity()) return true;
    // Über validity statt :invalid: Der Selektor prüft in jsdom erneut und meldet doppelt.
    const erstes = [...formular.elements].find((e) => (e as Feld).willValidate && !(e as Feld).validity.valid);
    if (erstes instanceof HTMLElement) feldZeigen(erstes);
    return false;
}

/** onsubmit eines Formulars mit novalidate: erst prüfen wie formularPruefen, dann senden. */
export function wennVollstaendig(senden: () => void): (e: SubmitEvent) => void {
    return (e) => {
        e.preventDefault();
        if (formularPruefen(e.currentTarget as HTMLFormElement)) senden();
    };
}
