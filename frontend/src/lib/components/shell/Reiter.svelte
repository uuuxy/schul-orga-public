<!-- Reiter.svelte – M3-Reiter (Secondary Tabs, 48 px hoch) als Navigation zwischen Ansichten einer Seite.
     Jeder Reiter ist ein Link, der aktive trägt aria-current="page". Welcher aktiv ist,
     entscheidet die Seite (Pfad oder Adressparameter). Steht im Kopf (PageHeader-Kinder). -->
<script module lang="ts">
    export interface ReiterEintrag {
        href: string;
        label: string;
        aktiv: boolean;
        /** Plakette mit Zahl, z. B. offene Entscheidungen; 0 blendet sie aus. */
        zaehler?: number;
        zaehlerLabel?: string;
    }
</script>

<script lang="ts">
    import Zaehler from "#lib/components/ui/Zaehler.svelte";

    let { eintraege, label }: { eintraege: ReiterEintrag[]; label: string } = $props();
</script>

<nav class="-mb-3 flex gap-1" aria-label={label}>
    {#each eintraege as reiter (reiter.href)}
        <a
            href={reiter.href}
            class="m3-state relative inline-flex h-12 items-center gap-2 px-4 text-sm font-semibold
                {reiter.aktiv ? 'text-primary' : 'text-on-surface-variant'}"
            aria-current={reiter.aktiv ? "page" : undefined}
        >
            {reiter.label}
            {#if reiter.zaehler}
                <Zaehler wert={reiter.zaehler} label={reiter.zaehlerLabel} />
            {/if}
            {#if reiter.aktiv}
                <span class="absolute inset-x-3 bottom-0 h-0.5 rounded-full bg-primary" aria-hidden="true"></span>
            {/if}
        </a>
    {/each}
</nav>
