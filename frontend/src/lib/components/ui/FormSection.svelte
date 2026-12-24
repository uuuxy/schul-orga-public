<!-- FormSection.svelte – ein Abschnitt im Formular: Karte mit Überschrift, 24 px zwischen den
     Feldreihen. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import Icon from "./Icon.svelte";
    import type { IconName } from "./iconNamen";

    interface Props {
        title: string;
        icon: IconName;
        /** Ein Satz unter der Überschrift, wo die Felder allein nicht reichen. */
        hinweis?: string;
        children: Snippet;
    }

    let { title, icon, hinweis, children }: Props = $props();
</script>

<section class="rounded-2xl bg-surface-container-lowest p-4 sm:p-6 print:break-inside-avoid print:p-0">
    <h2 class="mb-5 flex items-center gap-2 text-base font-medium text-on-surface">
        <Icon name={icon} groesse={24} class="text-primary" />
        {title}
    </h2>
    {#if hinweis}<p class="-mt-3 mb-5 text-sm text-on-surface-variant">{hinweis}</p>{/if}
    <div class="space-y-6">
        {@render children()}
    </div>
</section>
