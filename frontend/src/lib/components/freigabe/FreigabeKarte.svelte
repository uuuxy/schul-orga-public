<!-- FreigabeKarte.svelte – ein Antrag, zu dem eine Stelle gefragt ist: Kopf, was darin steht, und
     unten ihre Antwort. Derselbe Baustein für „Meine Freigaben“ und den Link aus der Mail; wie
     geantwortet und kommentiert wird, bestimmt die Seite. -->
<script lang="ts">
    import AntragInhalt from "#lib/components/task/AntragInhalt.svelte";
    import AntragKarteKopf from "#lib/components/task/AntragKarteKopf.svelte";
    import KommentarFeld from "#lib/components/task/KommentarFeld.svelte";
    import type { AntragFuerBeteiligte, Beteiligung } from "#lib/models/task.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";
    import FreigabeAntwort from "./FreigabeAntwort.svelte";

    interface Props {
        antrag: AntragFuerBeteiligte;
        beteiligung: Beteiligung;
        antworten: (zustimmung: boolean, text: string) => Promise<void>;
        kommentieren: (text: string) => Promise<void>;
        /** Danach neu laden. */
        geantwortet: () => Promise<void>;
        /** Allein auf der Seite: Titel als Überschrift der Seite, die Antwort bleibt unten sichtbar. */
        einzeln?: boolean;
        /** Beantwortet oder entschieden: Angaben und Verlauf stehen hinter je einem Knopf. */
        zugeklappt?: boolean;
    }

    let { antrag, beteiligung, antworten, kommentieren, geantwortet, einzeln = false, zugeklappt = false }: Props = $props();

    async function senden(zustimmung: boolean, text: string): Promise<void> {
        await antworten(zustimmung, text);
        toastState.addToast(zustimmung ? "Ihre Zustimmung ist gespeichert." : "Ihr Einwand ist gespeichert.", "success");
        await geantwortet();
    }
</script>

<div class="rounded-2xl bg-surface-container-lowest">
    <div class="space-y-5 p-4 sm:p-6">
        <AntragKarteKopf {antrag} ebene={einzeln ? 1 : 3} />
        <p class="text-sm text-on-surface-variant">Beteiligt als {beteiligung.stelle}</p>
        <AntragInhalt {antrag} {zugeklappt} />
        {#if antrag.darf?.includes("kommentieren")}
            <KommentarFeld
                id={antrag.id}
                kommentieren={async (text) => {
                    await kommentieren(text);
                    await geantwortet();
                }}
                zugeklappt
            />
        {/if}
    </div>
    <FreigabeAntwort
        {beteiligung}
        {antrag}
        antworten={senden}
        class="rounded-b-2xl border-t border-outline-variant/60 bg-surface-container-lowest p-4 sm:px-6 {einzeln ? 'sticky bottom-0' : ''}"
    />
</div>
