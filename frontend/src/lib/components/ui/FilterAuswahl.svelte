<!-- FilterAuswahl.svelte – ein Filter mit mehreren Werten als Chip mit Pfeil (M3 Filter chip mit
     Menü), etwa „Status“ in der Antragsliste oder „Jahrgang“ im Cockpit. Darüber liegt unsichtbar
     ein natives <select>, 48 px hoch: Am Handy öffnet es die Auswahl des Geräts. Der Chip zeigt den
     gewählten Wert und ist gefüllt, solange er etwas einschränkt. -->
<script lang="ts" generics="T extends string">
    import { tick } from "svelte";
    import Icon from "./Icon.svelte";

    interface Props {
        label: string;
        value: T;
        optionen: readonly { value: T; label: string }[];
        /** Der Wert, der nichts einschränkt. Ohne ihn bleibt der Chip umrandet. */
        alle?: T;
    }

    let { label, value = $bindable(), optionen, alle }: Props = $props();
    const schraenktEin = $derived(alle !== undefined && value !== alle);
    const gewaehlt = $derived(optionen.find((o) => o.value === value)?.label ?? label);

    /** Übernimmt die Wer-auch-immer-bindet-Seite den Wert nicht (etwa weil erst ein Dialog
     *  aufgeht), zeigt die Auswahl wieder den geltenden. */
    async function waehlen(auswahl: HTMLSelectElement): Promise<void> {
        value = auswahl.value as T;
        await tick();
        auswahl.value = value;
    }
</script>

<span class="relative isolate inline-flex shrink-0">
    <select
        aria-label={label}
        {value}
        onchange={(e) => waehlen(e.currentTarget)}
        class="peer absolute inset-x-0 -inset-y-2 z-10 cursor-pointer appearance-none bg-surface-container text-on-surface opacity-0"
    >
        {#each optionen as option (option.value)}<option value={option.value}>{option.label}</option>{/each}
    </select>
    <span
        aria-hidden="true"
        data-gewaehlt={schraenktEin || undefined}
        class="m3-chip outline-offset-2 outline-primary peer-hover:bg-surface-container peer-focus-visible:outline-2"
    >
        <span class="max-w-52 truncate">{gewaehlt}</span>
        <Icon name="arrow_drop_down" class="-mr-2" />
    </span>
</span>
