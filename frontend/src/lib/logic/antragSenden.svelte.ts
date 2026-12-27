/**
 * antragSenden.svelte.ts – „Abschicken“ im Antragsformular: erst die Anhänge, dann der Antrag. Fehlt
 * die Verbindung, bleibt das Formular stehen und sendet von selbst, sobald sie wieder da ist.
 * Zweimal ankommen kann ein Antrag dabei nicht: Er trägt vom ersten Versuch an dieselbe Nummer
 * (einreichung, backend/internal/store/task_create.go). Beim Bearbeiten überschreibt niemand, was
 * jemand anderes inzwischen gespeichert hat: Es kommt erst ins Formular (antragAbgleich.ts).
 */
import { antragAendern } from '#lib/api/antragAendern.ts';
import { ApiError, fehlertext } from '#lib/api/errors.ts';
import { taskService } from '#lib/api/taskService.ts';
import { toastState } from '#lib/state/toastState.svelte.ts';
import type { AntragsLogik } from './antragsLogik.svelte';

/** So lange nach einem Versuch ohne Verbindung geht der nächste los. */
export const PAUSE_MS = 10_000;

export class AntragSenden {
    laeuft = $state(false);
    /** Beim Bearbeiten: was inzwischen jemand anderes geändert hat und jetzt auch hier dasteht. */
    inzwischen = $state.raw<string[] | null>(null);
    /** Was im Formular stand, als die Verbindung fehlte. */
    private offen = $state<string | null>(null);
    private uhr: ReturnType<typeof setTimeout> | undefined;

    private readonly einreichung = crypto.randomUUID();
    /** Was schon unterwegs war, jeder Stand einmal. */
    private versuche: string[] = [];
    /** Schon hochgeladen: Beim nächsten Versuch gehen dieselben Dateien nicht noch einmal hinauf. */
    private hochgeladen = new WeakMap<File, number>();

    constructor(
        private antrag: AntragsLogik,
        private fertig: () => void,
    ) {}

    /** Geht von selbst ab, sobald die Verbindung wieder da ist. Wer noch etwas ändert, schickt selbst ab. */
    get wartet(): boolean {
        return this.offen !== null && this.offen === this.antrag.stand;
    }

    absenden = async (): Promise<void> => {
        if (this.laeuft) return;
        clearTimeout(this.uhr);
        this.laeuft = true;
        const { stand } = this.antrag;
        try {
            await this.senden(stand);
            this.offen = null;
            this.fertig();
        } catch (e) {
            await this.gescheitert(e, stand);
        } finally {
            this.laeuft = false;
        }
    };

    /** Zeit für den nächsten Versuch, oder das Netz ist zurück. */
    weiter = (): void => {
        if (this.wartet) void this.absenden();
        else this.offen = null;
    };

    beenden(): void {
        clearTimeout(this.uhr);
    }

    private async senden(stand: string): Promise<void> {
        const { antragId, vorhandeneAnhaenge } = this.antrag;
        const antrag = this.antrag.payload();
        antrag.attachments = [...vorhandeneAnhaenge.map(({ id }) => ({ id })), ...(await this.hochladen())];
        if (antragId !== null) return antragAendern.speichern(antragId, antrag);

        if (!this.versuche.includes(stand)) this.versuche.push(stand);
        const { id, bekannt } = await taskService.create({ ...antrag, einreichung: this.einreichung });
        // Ein früherer Versuch kam doch an, nur die Antwort nicht. Was seitdem anders ist, gehört hinein.
        if (bekannt && this.versuche.length > 1) await antragAendern.speichern(id, antrag);
    }

    private hochladen(): Promise<{ id: number }[]> {
        return Promise.all(
            this.antrag.dateien.map(async (datei) => {
                const id = this.hochgeladen.get(datei) ?? (await taskService.uploadAttachment(datei)).id;
                this.hochgeladen.set(datei, id);
                return { id };
            }),
        );
    }

    private async gescheitert(e: unknown, stand: string): Promise<void> {
        if (ApiError.ohneVerbindung(e)) {
            this.offen = stand;
            this.uhr = setTimeout(this.weiter, PAUSE_MS);
            return;
        }
        this.offen = null;
        if (ApiError.isConflict(e)) {
            if (await this.nachgezogen()) return;
            // Einen Anhang hat der Server inzwischen weggeräumt; beim nächsten Versuch geht er neu hinauf.
            this.hochgeladen = new WeakMap();
        }
        toastState.addToast(fehlertext(e, 'Das hat nicht geklappt. Bitte versuchen Sie es noch einmal.'), 'error');
    }

    /** War beim Bearbeiten jemand anderes schneller, kommt seine Fassung ins Formular. Gespeichert wird
     *  erst, wenn die Person sie gesehen hat. */
    private async nachgezogen(): Promise<boolean> {
        const { antragId, fassung } = this.antrag;
        const neu = antragId === null ? null : await antragAendern.laden(antragId).catch(() => null);
        if (!neu || neu.fassung === fassung) return false;
        this.inzwischen = this.antrag.uebernehmen(neu);
        return true;
    }
}
