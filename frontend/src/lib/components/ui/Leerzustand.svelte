<!-- Leerzustand.svelte – Einheitlicher leerer Zustand: Symbol, ein Satz, ein Hinweis und
     optional eine Handlung (als Kind, z. B. ein Link). Für leere Listen, leere Detailflächen
     und „nicht gefunden". -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import Icon from "./Icon.svelte";
    import type { IconName } from "./iconNamen";

    interface Props {
        icon: IconName;
        titel: string;
        hinweis?: string;
        children?: Snippet;
    }

    let { icon, titel, hinweis = "", children }: Props = $props();
</script>

<div class="flex h-full flex-col items-center justify-center gap-3 p-8 text-center text-on-surface-variant">
    <Icon name={icon} groesse={48} class="text-outline" />
    <p class="text-base text-on-surface">{titel}</p>
    {#if hinweis}
        <p class="max-w-sm text-sm">{hinweis}</p>
    {/if}
    {@render children?.()}
</div>
