<!-- Hinweis.svelte – ein Kasten mit Symbol: Es ist gerade anders als erwartet, und die Person soll es
     lesen, bevor sie weitermacht. Mit „alert“ liest ihn ein Screenreader sofort vor, mit „status“
     in der nächsten Pause. Dass eine Seite nicht laden konnte, sagt Ladezustand. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import Icon from "./Icon.svelte";
    import type { IconName } from "./iconNamen";

    interface Props {
        icon?: IconName;
        rolle?: "alert" | "status";
        children: Snippet;
    }

    let { icon = "info", rolle = "alert", children }: Props = $props();
</script>

<p role={rolle} class="no-print flex gap-3 rounded-2xl bg-secondary-container p-4 text-sm text-on-secondary-container">
    <Icon name={icon} />
    <span class="min-w-0 break-words">{@render children()}</span>
</p>
