<!-- ApprovalTimeline.svelte – Der Weg eines Antrags als senkrechter Verlauf: was geschehen
     ist, dann was aussteht. Wie eine Sendungsverfolgung: Man sieht auf einen Blick, wo der
     Antrag gerade liegt. Die Schritte baut buildTimeline() (verlauf.ts); hier wird nur
     gezeichnet. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import type { IconName } from "#lib/components/ui/iconNamen.ts";
    import { formatDate } from "#lib/utils/date.ts";
    import type { SchrittZustand, VerlaufsSchritt } from "./verlauf";

    interface Props {
        schritte: VerlaufsSchritt[];
        /** Kompakt für Listen: kleinere Abstände, Zeitpunkte ohne Uhrzeit. */
        kompakt?: boolean;
    }

    let { schritte, kompakt = false }: Props = $props();

    const SYMBOL: Record<SchrittZustand, { icon: IconName; farbe: string }> = {
        erledigt: { icon: "check_circle", farbe: "text-primary" },
        einwand: { icon: "report", farbe: "text-error" },
        offen: { icon: "hourglass_top", farbe: "text-on-surface-variant" },
        aktuell: { icon: "radio_button_checked", farbe: "text-primary" },
        info: { icon: "info", farbe: "text-on-surface-variant" },
        kommentar: { icon: "comment", farbe: "text-on-surface-variant" },
    };
</script>

<ol class="flex flex-col">
    {#each schritte as schritt, i (i)}
        {const s = $derived(SYMBOL[schritt.zustand])}
        {const letzter = $derived(i === schritte.length - 1)}
        <li class="relative flex gap-3 {kompakt ? 'pb-2' : 'pb-4'} last:pb-0">
            {#if !letzter}
                <span class="absolute left-[11px] top-6 bottom-0 w-px bg-outline-variant" aria-hidden="true"></span>
            {/if}
            <Icon name={s.icon} groesse={24} class="relative {s.farbe}" />
            <div class="min-w-0 flex-1 {kompakt ? 'text-xs' : 'text-sm'}">
                <p class="text-on-surface">
                    <span class="font-semibold">{schritt.titel}</span>
                    {#if schritt.text}<span class="text-on-surface-variant"> – {schritt.text}</span>{/if}
                    {#if schritt.zustand === "aktuell"}
                        <span class="ml-1 rounded-full bg-primary-container px-2 py-0.5 text-xs font-semibold text-on-primary-container"
                            >jetzt</span
                        >
                    {/if}
                </p>
                {#if schritt.zeit}
                    <p class="text-xs text-on-surface-variant">{formatDate(schritt.zeit, !kompakt)}</p>
                {/if}
            </div>
        </li>
    {/each}
</ol>
