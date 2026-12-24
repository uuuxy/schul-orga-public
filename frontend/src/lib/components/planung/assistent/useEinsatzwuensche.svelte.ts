/**
 * useEinsatzwuensche.svelte.ts – Zustand und Speichern für den Assistenten „Meine Einsatzwünsche“.
 *
 * Jede Angabe wird gespeichert, sobald die Lehrkraft das Feld verlässt; Wünsche und Fächer speichert
 * die Matrix beim Eintragen. „Absenden“ hält nur fest, dass sie fertig ist (abgegeben am …).
 * Das Soll rechnet der Server und schickt es mit.
 */
import { fehlertext } from "#lib/api/errors.ts";
import { planung } from "#lib/api/planung.ts";
import type { Folgeklasse, LehrkraftStunden, Sonstiges } from "#lib/models/api.gen.ts";
import { matrixState } from "#lib/state/matrixState.svelte.ts";
import { toastState } from "#lib/state/toastState.svelte.ts";
import { uiState } from "#lib/state/uiState.svelte.ts";
import { zahl } from "./anzeige";

export function useEinsatzwuensche() {
    let geladen = $state(false);
    let readOnly = $state(true);
    let frist = $state<string | null>(null);
    let stunden = $state<LehrkraftStunden>({ deputat: null, reduzierung: 0, grund: "" });
    let soll = $state<number | null>(null);
    let sonstiges = $state<Sonstiges>({ klassenleitung: "", ags: "", aufsichten: "", stundenplan: "", hinweis: "" });
    let abgegebenAm = $state<string | null>(null);
    let folgeklassen = $state<Folgeklasse[]>([]);
    let sendet = $state(false);

    async function laden() {
        geladen = false;
        // Zuerst das Schuljahr, für das geplant wird; alles Weitere gehört zu ihm.
        const phase = await planung.phasenstand();
        uiState.schoolYear = phase.school_year;
        const [angaben, vorschlaege] = await Promise.all([
            planung.meineEinsatzwuensche(phase.school_year),
            planung.folgeklassen(phase.school_year),
            matrixState.laden("eigene"),
        ]);
        readOnly = !phase.laeuft;
        frist = phase.frist;
        stunden = { deputat: angaben.deputat, reduzierung: angaben.reduzierung, grund: angaben.grund };
        soll = angaben.soll;
        const { klassenleitung, ags, aufsichten, stundenplan, hinweis } = angaben;
        sonstiges = { klassenleitung, ags, aufsichten, stundenplan, hinweis };
        abgegebenAm = angaben.abgegeben_am;
        folgeklassen = vorschlaege;
        geladen = true;
    }

    async function speichereStunden() {
        if (readOnly) return;
        try {
            const antwort = await planung.speichereStunden(uiState.schoolYear, {
                deputat: zahl(stunden.deputat), reduzierung: zahl(stunden.reduzierung) ?? 0, grund: stunden.grund ?? "",
            });
            soll = antwort.soll;
        } catch (e) {
            toastState.addToast(fehlertext(e, "Ihre Stunden konnten nicht gespeichert werden."), "error");
        }
    }

    async function speichereSonstiges() {
        if (readOnly) return;
        try {
            await planung.speichereSonstiges(uiState.schoolYear, $state.snapshot(sonstiges));
        } catch (e) {
            toastState.addToast(fehlertext(e, "Ihre Angaben konnten nicht gespeichert werden."), "error");
        }
    }

    async function absenden() {
        sendet = true;
        try {
            abgegebenAm = (await planung.gibAb(uiState.schoolYear)).abgegeben_am;
            toastState.addToast("Einsatzwünsche abgegeben.", "success");
        } catch (e) {
            toastState.addToast(fehlertext(e, "Ihre Einsatzwünsche konnten nicht abgesendet werden."), "error");
        } finally {
            sendet = false;
        }
    }

    return {
        get geladen() { return geladen; },
        get readOnly() { return readOnly; },
        get frist() { return frist; },
        get stunden() { return stunden; },
        get soll() { return soll; },
        get sonstiges() { return sonstiges; },
        get abgegebenAm() { return abgegebenAm; },
        get folgeklassen() { return folgeklassen; },
        get sendet() { return sendet; },
        laden,
        speichereStunden,
        speichereSonstiges,
        absenden
    };
}

export type Einsatzwuensche = ReturnType<typeof useEinsatzwuensche>;
