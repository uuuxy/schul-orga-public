<!-- AntwortFormular.svelte – Die Antwort einer Stelle: zustimmen (Kommentar freiwillig) oder
     Einwand (mit Begründung). Danach entscheidet die Schulleitung. -->
<script lang="ts">
    import { ApiError } from "#lib/api/errors.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";

    interface Props {
        antworten: (zustimmung: boolean, text: string) => Promise<void>;
        /** Beim Ändern einer Antwort: zurück zur gespeicherten Antwort. */
        onabbrechen?: () => void;
    }

    let { antworten, onabbrechen }: Props = $props();

    let wahl = $state<"zustimmen" | "einwand" | null>(null);
    let text = $state("");
    let fehler = $state<string | undefined>();
    let sendet = $state(false);

    function zurueck(): void {
        wahl = null;
        text = "";
        fehler = undefined;
    }

    async function senden(event: SubmitEvent): Promise<void> {
        event.preventDefault();
        if (wahl === "einwand" && !text.trim()) {
            fehler = "Bitte begründen Sie Ihren Einwand.";
            return;
        }
        sendet = true;
        try {
            await antworten(wahl === "zustimmen", text.trim());
        } catch (e) {
            toastState.addToast(e instanceof ApiError ? e.message : "Ihre Antwort konnte nicht gespeichert werden.", "error");
        } finally {
            sendet = false;
        }
    }
</script>

{#if wahl === null}
    <div class="flex flex-wrap items-center gap-3">
        <p class="text-sm text-on-surface-variant">Stimmen Sie dem Antrag zu? Danach entscheidet die Schulleitung.</p>
        <div class="ml-auto flex flex-wrap justify-end gap-3">
            {#if onabbrechen}
                <Button variant="text" onclick={onabbrechen}>Abbrechen</Button>
            {/if}
            <Button variant="outlined" onclick={() => (wahl = "einwand")}>Einwand</Button>
            <Button variant="filled" onclick={() => (wahl = "zustimmen")}>Zustimmen</Button>
        </div>
    </div>
{:else}
    <form class="flex w-full flex-col gap-2" novalidate onsubmit={senden}>
        <FloatingLabelTextarea
            id="antwort-text"
            label={wahl === "zustimmen" ? "Kommentar (optional)" : "Begründung"}
            bind:value={text}
            rows={2}
            required={wahl === "einwand"}
            error={fehler}
            oninput={() => (fehler = undefined)}
        />
        <div class="flex justify-end gap-3">
            <Button variant="text" onclick={zurueck} disabled={sendet}>Abbrechen</Button>
            <Button type="submit" variant="filled" disabled={sendet}>
                {wahl === "zustimmen" ? "Zustimmen" : "Einwand senden"}
            </Button>
        </div>
    </form>
{/if}
