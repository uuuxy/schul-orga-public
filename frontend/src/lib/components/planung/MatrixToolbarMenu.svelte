<!-- MatrixToolbarMenu.svelte – das ⋮-Menü im Cockpit, nur für die Schulleitung: offene Stunden,
     Lehrkräfte und der automatische Vorschlag. Alles, was zum Jahresablauf gehört, steht
     auf der Planungsseite. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import Menue, { type MenueEintrag } from "#lib/components/ui/Menue.svelte";
    import { matrixState } from "#lib/state/matrixState.svelte.ts";

    let {
        leisteOffen = $bindable(),
        uebersichtOffen = $bindable(false)
    }: {
        leisteOffen: boolean;
        uebersichtOffen?: boolean;
    } = $props();

    const eintraege = $derived<MenueEintrag[]>([
        { label: "Offene Stunden", aktion: () => (uebersichtOffen = true) },
        { label: leisteOffen ? "Lehrkräfte ausblenden" : "Lehrkräfte einblenden", aktion: () => (leisteOffen = !leisteOffen) },
        matrixState.vorschlag
            ? { label: "Vorschlag beenden", trenner: true, aktion: matrixState.beendeVorschlag }
            : { label: "Vorschlag ansehen", trenner: true, aktion: () => void matrixState.zeigeVorschlag() }
    ]);
</script>

<Menue label="Mehr Aktionen" {eintraege}>
    {#snippet ausloeser(verbindung)}
        <button {...verbindung} type="button" class="btn-icon" aria-label="Mehr Aktionen">
            <Icon name="more_vert" groesse={24} />
        </button>
    {/snippet}
</Menue>
