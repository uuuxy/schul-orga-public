<!-- MeineSeite.svelte – der Rahmen der eigenen Seiten (Neuer Antrag, Meine Anträge, Meine
     Freigaben, Mein Zweig, Mein Unterricht, Antrag bearbeiten): Titel und Inhalt in einer Spalte.
     Läuft die Abfrage der Einsatzwünsche, steht der Hinweis darauf darüber. -->
<script lang="ts" module>
    /** Der Knopf vor dem Titel: ein Pfeil zurück oder, wo etwas offen ist, ein Kreuz. */
    export interface Zurueck {
        href: string;
        label: string;
        icon: "arrow_back" | "close";
    }
</script>

<script lang="ts">
    import type { Snippet } from "svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { persoenlich } from "#lib/state/persoenlich.svelte.ts";
    import { formatDate } from "#lib/utils/date.ts";

    interface Props {
        titel: string;
        untertitel?: string;
        zurueck?: Zurueck;
        children: Snippet;
    }

    let { titel, untertitel, zurueck, children }: Props = $props();
    /** Mitten in einem Formular stört der Hinweis nur, und wer nicht zum Kollegium gehört, wird nicht gefragt. */
    const phase = $derived(zurueck || !authState.kuerzel ? null : persoenlich.phase);
</script>

<svelte:head>
    <title>{titel} · Schul-Orga</title>
</svelte:head>

<main class="flex-1 bg-surface-container px-4 py-6 sm:px-6 md:py-10 print:bg-transparent print:p-0">
    <div class="mx-auto max-w-4xl">
        {#if phase?.laeuft && phase.frist}
            <a href="/meine-wuensche" class="no-print m3-state mb-6 flex items-center gap-3 rounded-2xl bg-tertiary-container p-4 text-sm text-on-tertiary-container no-underline">
                <Icon name="assignment" groesse={24} />
                <span class="flex-1">
                    <span class="font-semibold">Jahresplanung {phase.school_year}:</span>
                    Bitte tragen Sie Ihre Einsatzwünsche bis {formatDate(phase.frist, false)} ein.
                </span>
                <span class="flex shrink-0 items-center gap-1 font-semibold">Eintragen <Icon name="arrow_forward" /></span>
            </a>
        {/if}
        <div class="mb-6 flex items-start gap-2">
            {#if zurueck}
                <a href={zurueck.href} class="btn-icon no-print -mt-1 -ml-2" title={zurueck.label} aria-label={zurueck.label}>
                    <Icon name={zurueck.icon} groesse={24} />
                </a>
            {/if}
            <div class="min-w-0">
                <h1 class="text-2xl text-on-surface">{titel}</h1>
                {#if untertitel}<p class="mt-1 text-sm text-on-surface-variant wrap-anywhere">{untertitel}</p>{/if}
            </div>
        </div>
        {@render children()}
    </div>
</main>
