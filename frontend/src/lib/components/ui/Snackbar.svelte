<!--
    Snackbar.svelte – die M3-Snackbar. Steht einmal im Layout und zeigt toastState.aktuell.

    Wie in den Google-Apps: eine Meldung zur Zeit, auf dem Handy unten über die volle Breite,
    ab mittlerer Breite unten links, nicht eingefärbt. Fehler liest ein Screenreader sofort vor
    (role="alert"), alles andere, sobald er Zeit hat (aria-live="polite"). Ist ein Dialog offen,
    zeigt der die Meldung (ModalWrapper): Dahinter läge sie im Dunkeln und bliebe stumm.
-->
<script lang="ts">
    import Icon from "./Icon.svelte";
    import { fade, fly } from "svelte/transition";
    import Button from "./Button.svelte";
    import { fenster } from "#lib/state/fenster.svelte.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";

    interface Props {
        /** Auf dem Handy liegt unten die Navigationsleiste (80 px); die Snackbar sitzt darüber. */
        ueberNavigationsleiste?: boolean;
        /** Der Dialog, in dem sie steht; ohne Angabe das Layout. */
        dialog?: string;
    }

    let { ueberNavigationsleiste = false, dialog }: Props = $props();
</script>

<div
    aria-live="polite"
    class="pointer-events-none fixed inset-x-4 z-[100] grid md:inset-x-auto md:bottom-6 md:left-6 {ueberNavigationsleiste ? 'bottom-24' : 'bottom-4'}"
>
    {#if toastState.aktuell && fenster.oberstes === dialog}
        {const meldung = $derived(toastState.aktuell)}
        {#key meldung.id}
            <!-- Dieselbe Rasterzelle: Die alte Meldung blendet aus, während die neue einfährt. -->
            <div
                in:fly={{ y: 16, duration: 200 }}
                out:fade={{ duration: 150 }}
                role={meldung.type === "error" ? "alert" : undefined}
                class="pointer-events-auto col-start-1 row-start-1 flex min-h-12 items-center gap-1 rounded-sm bg-inverse-surface py-1 pl-4 pr-1 text-sm text-inverse-on-surface shadow-elevation-3 md:min-w-[344px] md:max-w-[672px]"
            >
                <span class="flex-1 py-2">{meldung.message}</span>
                <Button
                    variant="icon"
                    class="text-inverse-on-surface"
                    aria-label="Meldung schließen"
                    onclick={() => toastState.removeToast(meldung.id)}
                >
                    <Icon name="close" groesse={24} />
                </Button>
            </div>
        {/key}
    {/if}
</div>
