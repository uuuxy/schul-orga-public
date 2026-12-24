<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    interface Props {
        label: string;
        selected: boolean;
        onclick?: () => void;
    }

    let {
        label,
        selected = $bindable(false),
        onclick
    }: Props = $props();

    function handleClick() {
        selected = !selected;
        if (onclick) {
            onclick();
        }
    }
</script>

<!-- Filterchip wie in Material 3: ausgewählt mit Häkchen und Secondary Container, der Zustand
     steht für Screenreader in aria-pressed. Aussehen und Tippfläche: .m3-chip (components.css). -->
<button type="button" aria-pressed={selected} class="m3-chip" onclick={handleClick}>
    {#if selected}
        <Icon name="check" groesse={18} class="-ml-2" />
    {/if}
    {label}
</button>
