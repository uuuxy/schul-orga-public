<!-- AblaufZeile.svelte – eine Zeile der Planungsseite: ihr Stand und rechts ihr Knopf. Das Symbol
     davor zeigt, ob der Schritt offen ist, läuft oder fertig; ohne Zustand steht ein eigenes. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import type { IconName } from "#lib/components/ui/iconNamen.ts";
    import ListenZeile from "#lib/components/ui/ListenZeile.svelte";
    import type { Zustand } from "./ablaufTexte";

    interface Props {
        titel: string;
        text: string;
        zustand?: Zustand;
        icon?: IconName;
        /** Der Knopf der Zeile. */
        children?: Snippet;
    }

    let { titel, text, zustand, icon, children }: Props = $props();
    const ZEICHEN: Record<Zustand, IconName> = { offen: "radio_button_unchecked", laeuft: "pending", fertig: "check_circle" };
</script>

<ListenZeile {titel} {text} hinten={children}>
    {#snippet vorne()}
        <Icon
            name={icon ?? ZEICHEN[zustand ?? "offen"]}
            groesse={24}
            gefuellt={zustand === "fertig"}
            class={zustand === "fertig" || zustand === "laeuft" ? "text-primary" : "text-on-surface-variant"}
        />
    {/snippet}
</ListenZeile>
