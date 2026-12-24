/**
 * antragsLogik.svelte.ts – ein Antrag im Formular: beim Stellen leer, beim Bearbeiten mit dem
 * gespeicherten gefüllt. Was jeder Antrag hat (Titel, Klasse, Datum, Beschreibung), steht hier, was
 * nur seine Art abfragt, in angaben (formulararten.ts). Angaben, die das Formular nicht kennt,
 * bleiben darin und gehen beim Speichern unverändert zurück.
 */
import type { AntragFormular, Attachment, CreateTaskPayload } from '#lib/models/task.ts';
import { angabenLesen } from '#lib/utils/angaben.ts';
import { GANZE_SCHULE } from '#lib/utils/klassen.ts';
import { formularart } from './formulararten';

export class AntragsLogik {
    readonly art: string;
    /** Beim Bearbeiten die Nummer des gespeicherten Antrags. */
    readonly antragId: number | null = null;

    titel = $state('');
    klasse = $state('');
    /** Der Termin als JJJJ-MM-TT, wie ihn das Datumsfeld liefert. */
    datum = $state('');
    beschreibung = $state('');
    angaben = $state<object>({});

    /** Die beiden Bestätigungen der Tagesexkursion. */
    scheduleMatched = $state(false);
    complianceVerified = $state(false);

    dateien = $state.raw<File[]>([]);
    /** Beim Bearbeiten die schon gespeicherten Anhänge, die bleiben. */
    vorhandeneAnhaenge = $state.raw<Attachment[]>([]);

    constructor(art: string, vorlage?: AntragFormular) {
        this.art = art;
        this.angaben = structuredClone(formularart(art)?.leer ?? {});
        if (!vorlage) return;
        this.antragId = vorlage.id;
        this.titel = vorlage.title;
        this.klasse = vorlage.class === GANZE_SCHULE ? '' : vorlage.class;
        this.datum = vorlage.due_date?.slice(0, 10) ?? '';
        this.beschreibung = vorlage.description;
        Object.assign(this.angaben, angabenLesen(vorlage.details));
        this.scheduleMatched = vorlage.schedule_matched;
        this.complianceVerified = vorlage.compliance_verified;
        this.vorhandeneAnhaenge = vorlage.attachments;
    }

    /** Alles, was im Formular steht, als Text: Daran lässt sich sehen, ob jemand etwas geändert hat. */
    get stand(): string {
        const dateien = this.dateien.map(({ name, size, lastModified }) => [name, size, lastModified]);
        return JSON.stringify([this.payload(), this.vorhandeneAnhaenge.map(({ id }) => id), dateien]);
    }

    /** Was das Formular schickt, beim Stellen wie beim Bearbeiten; die Anhänge kommen erst beim Senden dazu. */
    payload(): CreateTaskPayload {
        const formular = formularart(this.art);
        const angaben = $state.snapshot(this.angaben);
        return {
            title: formular?.titel?.(angaben) ?? this.titel,
            description: this.beschreibung,
            class: this.klasse.trim() || (formular?.ohneKlasse ?? ''),
            category: this.art,
            due_date: this.datum ? `${this.datum}T00:00:00Z` : undefined,
            details: formular ? JSON.stringify(angaben) : undefined,
            schedule_matched: this.scheduleMatched,
            compliance_verified: this.complianceVerified,
        };
    }
}
