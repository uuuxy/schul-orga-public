<!-- ZeitFelder.svelte – Schulstunden und Uhrzeiten eines Vorhabens: Wer die Stunden tippt („1-4“),
     bekommt die Uhrzeiten dazu, wer die Uhrzeiten wählt, die Stunden. Alles ist freiwillig, nur
     eine Uhrzeit allein sagt nichts. -->
<script lang="ts">
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import { stundenZu, uhrzeitenZu } from "#lib/utils/schulstunden.ts";

    interface Props {
        stunden: string;
        von: string;
        bis: string;
    }

    let { stunden = $bindable(), von = $bindable(), bis = $bindable() }: Props = $props();

    function ausStunden(): void {
        const zeiten = uhrzeitenZu(stunden);
        if (zeiten) ({ von, bis } = zeiten);
    }

    function ausUhrzeiten(): void {
        if (von && bis) stunden = stundenZu(von, bis);
    }
</script>

<div class="grid grid-cols-2 items-start gap-x-4 gap-y-6 sm:grid-cols-3">
    <div class="max-sm:col-span-2">
        <FloatingLabelInput id="schulstunden" label="Schulstunden" placeholder="z. B. 1-4" bind:value={stunden} oninput={ausStunden} />
    </div>
    <FloatingLabelInput id="uhrzeit-von" type="time" label="Von" bind:value={von} required={!!bis} onchange={ausUhrzeiten} />
    <FloatingLabelInput id="uhrzeit-bis" type="time" label="Bis" bind:value={bis} required={!!von} onchange={ausUhrzeiten} />
</div>
