/**
 * matrixState.svelte.ts – die Planungsmatrix: Klassen, Fächer, Wünsche und Zuteilungen, dazu das
 * Kollegium. Stunden rechnet die Oberfläche nicht selbst: Sie kommen je Zelle fertig vom Server.
 *
 * Zwei Ansichten: das Cockpit der Schulleitung und die Matrix im Assistenten. Dort sieht eine
 * Lehrkraft, wer sich wo eingetragen hat, und trägt ihre eigenen Wünsche ein; Zuteilungen und die
 * Stunden der anderen bekommt sie gar nicht erst geschickt.
 */
import { fehlertext } from "#lib/api/errors.ts";
import { planung } from "#lib/api/planung.ts";
import type { Class, Planungslehrkraft, Subject, Vorschlag, Wish, Zuteilung } from "#lib/models/api.gen.ts";
import { authState } from "./authState.svelte";
import { eintraege, jeZelle } from "./eintraege";
import { toastState } from "./toastState.svelte";
import { uiState } from "./uiState.svelte";

export type Ansicht = "cockpit" | "eigene";

/** Eine Lehrkraft im Cockpit mit ihren Fächern, ihrem Soll, ihren Angaben und den zugeteilten Stunden. */
export type LehrkraftImCockpit = Planungslehrkraft & { zugeteilt: number };

class MatrixState {
    classes = $state.raw<Class[]>([]);
    subjects = $state.raw<Subject[]>([]);
    /** Die eigenen Fächer der angemeldeten Lehrkraft; im Cockpit leer. */
    meineFaecher = $state.raw<Subject[]>([]);
    wuensche = $state.raw<Wish[]>([]);
    zuteilungen = $state.raw<Zuteilung[]>([]);
    /** Der automatische Vorschlag, solange die Schulleitung ihn ansieht. Rechnen tut ihn der Server. */
    vorschlag = $state.raw<Vorschlag | null>(null);
    loading = $state(false);
    errorMsg = $state("");

    #ansicht: Ansicht = "eigene";
    #stundenJeZelle = $state.raw<Record<string, number>>({});
    #kollegium = $state.raw<Planungslehrkraft[]>([]);

    /** Was die Matrix zeigt: beim Vorschlag so, wie es nach dem Übernehmen aussähe. */
    gezeigteZuteilungen = $derived(
        this.vorschlag ? [...this.zuteilungen.filter((z) => z.herkunft === "hand"), ...this.vorschlag.zuteilungen] : this.zuteilungen,
    );

    /** Das Kollegium nach Kürzel. Eine neue Zuteilung zählt sofort mit. */
    lehrkraefte = $derived.by<LehrkraftImCockpit[]>(() => {
        const zugeteilt: Record<string, number> = {};
        for (const z of this.gezeigteZuteilungen) zugeteilt[z.user_kuerzel] = (zugeteilt[z.user_kuerzel] ?? 0) + this.stundenIn(z.class_id, z.subject_id);
        return this.#kollegium.map((l) => ({ ...l, zugeteilt: zugeteilt[l.kuerzel] ?? 0 }));
    });

    #ordneWuensche = jeZelle<Wish>();
    #ordneZuteilungen = jeZelle<Zuteilung>();
    wuenscheIn = $derived(this.#ordneWuensche(this.wuensche));
    zuteilungenIn = $derived(this.#ordneZuteilungen(this.gezeigteZuteilungen));
    #konflikte = $derived(new Set(this.vorschlag?.konflikte.map((k) => `${k.class_id}-${k.subject_id}`)));

    #wuensche = eintraege<Wish>(() => this.wuensche, (schritt) => this.einarbeiten(() => (this.wuensche = schritt(this.wuensche))));
    #zuteilungen = eintraege<Zuteilung>(() => this.zuteilungen, (schritt) => this.einarbeiten(() => (this.zuteilungen = schritt(this.zuteilungen))));
    #faecherSpeichern: Promise<unknown> = Promise.resolve();
    #ladevorgang = 0;
    #vorschau = 0;
    #neuestes: Promise<void> = Promise.resolve();
    #nachDemLaden: (() => void)[] = [];

    /** Wochenstunden einer Zelle; 0: Dieses Fach hat die Klasse nicht. */
    stundenIn = (classId: number, subjectId: string): number => this.#stundenJeZelle[`${classId}-${subjectId}`] ?? 0;
    /** Ob der Vorschlag diese Zelle der Schulleitung überlässt; ohne Vorschlag undefined. */
    konfliktImVorschlag = (classId: number, subjectId: string): boolean | undefined =>
        this.vorschlag ? this.#konflikte.has(`${classId}-${subjectId}`) : undefined;
    lehrkraft = (kuerzel: string): LehrkraftImCockpit | undefined => this.lehrkraefte.find((l) => l.kuerzel === kuerzel);

    /** Lädt alles neu, ohne Angabe für die Ansicht, die gerade offen ist. Fertig ist es mit dem neuesten Stand. */
    laden = (ansicht: Ansicht = this.#ansicht): Promise<void> => (this.#neuestes = this.#laden(ansicht, ++this.#ladevorgang));

    async #laden(ansicht: Ansicht, vorgang: number): Promise<void> {
        const jahr = uiState.schoolYear;
        const cockpit = ansicht === "cockpit";
        this.#ansicht = ansicht;
        this.loading = true;
        try {
            const [matrix, wuensche, meineFaecher, kollegium, zuteilungen] = await Promise.all([
                planung.matrix(jahr),
                planung.wuensche(jahr),
                cockpit ? [] : planung.meineFaecher(),
                cockpit ? planung.lehrkraefte(jahr) : [],
                cockpit ? planung.zuteilungen(jahr) : [],
            ]);
            // Es zählt nur das neueste Laden: Dieses gehört zu einem anderen Schuljahr oder älteren Stand.
            if (vorgang !== this.#ladevorgang) return this.#neuestes;
            this.classes = matrix.classes;
            this.subjects = matrix.subjects;
            this.#stundenJeZelle = matrix.stunden_je_zelle;
            this.wuensche = wuensche;
            this.meineFaecher = meineFaecher;
            this.#kollegium = kollegium;
            this.zuteilungen = zuteilungen;
            this.errorMsg = "";
        } catch (e) {
            if (vorgang !== this.#ladevorgang) return this.#neuestes;
            this.errorMsg = fehlertext(e, "Die Planung konnte nicht geladen werden.");
        }
        this.loading = false;
        for (const aendern of this.#nachDemLaden.splice(0)) aendern();
    }

    /** Eine eigene Änderung oder eine Live-Meldung. Wird gerade geladen, gilt sie danach noch einmal: Was ankommt, kann älter sein. */
    einarbeiten(aendern: () => void): void {
        aendern();
        if (this.loading) this.#nachDemLaden.push(aendern);
    }

    /** Rechnet den Vorschlag neu; ein Wunsch oder eine Zuteilung mehr ändert ihn. Es zählt die letzte
     *  Anfrage, und keine mehr, sobald er übernommen oder beendet ist. */
    zeigeVorschlag = async (): Promise<void> => {
        const jahr = uiState.schoolYear;
        const vorschau = ++this.#vorschau;
        try {
            const vorschlag = await planung.vorschlag(jahr);
            if (vorschau === this.#vorschau && jahr === uiState.schoolYear) this.vorschlag = vorschlag;
        } catch (e) {
            toastState.addToast(fehlertext(e, "Der Vorschlag konnte nicht berechnet werden."), "error");
        }
    };

    beendeVorschlag = (): void => {
        this.#vorschau++;
        this.vorschlag = null;
    };

    /** Trägt den eigenen Wunsch ein oder ändert seine Stufe. */
    wuenschen = (classId: number, subjectId: string, stufe: number): Promise<boolean> => {
        const wunsch = { class_id: classId, subject_id: subjectId, priority: stufe, school_year: uiState.schoolYear };
        return this.#wuensche.hinzufuegen({ ...wunsch, user_id: 0, user_kuerzel: authState.kuerzel }, () => planung.wuenschen(wunsch),
            "Ihr Wunsch konnte nicht gespeichert werden.");
    };

    loescheWunsch = (id: number): Promise<void> =>
        this.#wuensche.entfernen(id, (nummer) => planung.loescheWunsch(nummer, uiState.schoolYear), "Ihr Wunsch konnte nicht gelöscht werden.");

    /** Speichert die eigenen Fächer, der Reihe nach: Es gilt die zuletzt gewählte Liste. */
    setzeMeineFaecher = (faecher: Subject[]): void => {
        this.meineFaecher = faecher;
        const jahr = uiState.schoolYear;
        this.#faecherSpeichern = this.#faecherSpeichern
            .then(() => planung.setzeMeineFaecher(jahr, faecher.map((f) => f.id)))
            .catch((e) => toastState.addToast(fehlertext(e, "Ihre Fächer konnten nicht gespeichert werden."), "error"));
    };

    /** Eine Zuteilung legt keinen Wunsch an (docs/ERLEDIGT.md, Schritt 5). */
    teileZu = (classId: number, subjectId: string, kuerzel: string): Promise<boolean> => {
        const zuteilung = { school_year: uiState.schoolYear, class_id: classId, subject_id: subjectId, user_kuerzel: kuerzel };
        return this.#zuteilungen.hinzufuegen({ ...zuteilung, user_id: 0, herkunft: "hand", created_at: "" }, () => planung.teileZu(zuteilung),
            "Die Zuteilung konnte nicht gespeichert werden.");
    };

    entferneZuteilung = (id: number): Promise<void> =>
        this.#zuteilungen.entfernen(id, planung.entferneZuteilung, "Die Zuteilung konnte nicht entfernt werden.");

    /** Zieht eine Zuteilung in eine andere Zelle: dort neu, hier weg. */
    verschiebeZuteilung = async (id: number, classId: number, subjectId: string): Promise<void> => {
        const z = this.zuteilungen.find((x) => x.id === id);
        if (!z || (z.class_id === classId && z.subject_id === subjectId)) return;
        if (await this.teileZu(classId, subjectId, z.user_kuerzel)) await this.entferneZuteilung(id);
    };
}

export const matrixState = new MatrixState();
