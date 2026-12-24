<!-- LehrkraefteBlatt.svelte – die Liste der Lehrkräfte als modales Blatt am rechten Rand (M3 Modal
     side sheet): zum Zuteilen ohne Ziehen, mit Tastatur und Finger, und auf schmalen Bildschirmen
     statt der Lehrkräfte-Leiste. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import ModalWrapper from "#lib/components/ui/ModalWrapper.svelte";
    import LehrkraefteListe from "./LehrkraefteListe.svelte";
    import type { Zelle } from "./lehrkraefte";

    interface Props {
        titel: string;
        text: string;
        zelle?: Zelle | null;
        ohne?: string[];
        onwaehle: (kuerzel: string) => void;
        onclose: () => void;
    }

    let { titel, text, zelle = null, ohne = [], onwaehle, onclose }: Props = $props();
    const id = $props.id();
</script>

<ModalWrapper {onclose} labelledby={id} class="my-0 mr-0 h-dvh max-h-none w-[min(22.5rem,calc(100%-3.5rem))] rounded-l-2xl bg-surface-container-low p-0 shadow-elevation-1">
    <div class="flex h-full flex-col">
        <div class="flex items-start gap-2 py-3 pl-4 pr-2">
            <div class="min-w-0 flex-1 pt-2">
                <h2 {id} class="text-xl text-on-surface">{titel}</h2>
                <p class="mt-1 text-sm text-on-surface-variant">{text}</p>
            </div>
            <button type="button" class="btn-icon" onclick={onclose} aria-label="Schließen"><Icon name="close" groesse={24} /></button>
        </div>
        <LehrkraefteListe {zelle} {ohne} {onwaehle} />
    </div>
</ModalWrapper>
