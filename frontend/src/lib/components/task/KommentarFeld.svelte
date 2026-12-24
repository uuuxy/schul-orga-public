<!-- KommentarFeld.svelte – Ein Kommentar unter dem Verlauf eines Antrags. Alle Beteiligten lesen ihn
     dort mit, anders als die internen Notizen. In den Karten der Lehrkräfte und Stellen steht zuerst
     nur ein Knopf: Dort ist ein Kommentar die Ausnahme. -->
<script lang="ts">
    import { fehlertext } from "#lib/api/errors.ts";
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";

    interface Props {
        id: number;
        /** Speichert und lädt neu, damit der Kommentar im Verlauf steht. */
        kommentieren: (text: string) => Promise<void>;
        zugeklappt?: boolean;
    }

    let { id, kommentieren, zugeklappt = false }: Props = $props();

    /** Wie im Backend (kommentarHoechstlaenge). */
    const HOECHSTLAENGE = 2000;

    let offen = $state(false);
    let text = $state("");
    let sendet = $state(false);
    let fehler = $state<string | undefined>();

    function schliessen(): void {
        offen = false;
        text = "";
        fehler = undefined;
    }

    async function senden(event: SubmitEvent): Promise<void> {
        event.preventDefault();
        if (!text.trim() || sendet) return;
        sendet = true;
        fehler = undefined;
        try {
            await kommentieren(text);
            schliessen();
        } catch (e) {
            fehler = fehlertext(e, "Der Kommentar konnte nicht gespeichert werden.");
        } finally {
            sendet = false;
        }
    }
</script>

{#if zugeklappt && !offen}
    <button type="button" class="btn-text btn-sm -ml-3 inline-flex items-center gap-1.5" onclick={() => (offen = true)}>
        <Icon name="add_comment" groesse={18} /> Kommentar schreiben
    </button>
{:else}
    <form class="flex w-full flex-col gap-2" onsubmit={senden}>
        <FloatingLabelTextarea
            id="kommentar_{id}"
            label="Kommentar für alle Beteiligten"
            bind:value={text}
            rows={2}
            maxlength={HOECHSTLAENGE}
            error={fehler}
        />
        <div class="flex justify-end gap-2">
            {#if zugeklappt}<Button variant="text" onclick={schliessen}>Abbrechen</Button>{/if}
            <Button type="submit" variant="tonal" disabled={!text.trim() || sendet}>Kommentieren</Button>
        </div>
    </form>
{/if}
