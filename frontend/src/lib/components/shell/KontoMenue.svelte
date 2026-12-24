<!-- KontoMenue.svelte – das Konto wie in den Google-Apps: Der Kreis mit dem Kürzel öffnet, wer
     angemeldet ist, die eigenen Seiten, das Design und „Abmelden“. -->
<script lang="ts">
    import { goto } from "$app/navigation";
    import Menue, { type MenueEintrag } from "#lib/components/ui/Menue.svelte";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { themeState, type Theme } from "#lib/state/themeState.svelte.ts";
    import type { Ziel } from "./ziele";

    /** Eigene Seiten, die nicht schon in der Navigation stehen. */
    let { seiten }: { seiten: Ziel[] } = $props();

    const DESIGNS: [Theme, string][] = [
        ["system", "Design wie am Gerät"],
        ["light", "Helles Design"],
        ["dark", "Dunkles Design"],
    ];

    async function abmelden(): Promise<void> {
        await authState.logout();
        await goto("/login", { replace: true });
    }

    const eintraege = $derived<MenueEintrag[]>([
        ...seiten.map((s) => ({ label: s.label, icon: s.icon, href: s.href })),
        ...DESIGNS.map(([design, label], i) => ({
            label, trenner: i === 0, gewaehlt: themeState.mode === design, aktion: () => themeState.setMode(design),
        })),
        { label: "Abmelden", icon: "logout", trenner: true, aktion: abmelden },
    ]);
</script>

<Menue label="Konto" kopf={authState.email} {eintraege}>
    {#snippet ausloeser(attribute)}
        <button type="button" class="btn-icon" title={authState.email} aria-label="Konto von {authState.email}" {...attribute}>
            <span class="flex h-8 min-w-8 items-center justify-center rounded-full bg-primary-container px-1 text-xs font-semibold text-on-primary-container">
                {authState.kuerzel || authState.email.slice(0, 1).toUpperCase()}
            </span>
        </button>
    {/snippet}
</Menue>
