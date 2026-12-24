<!-- M3Checkbox.svelte – Checkbox nach M3. Mit required ist sie eine Pflicht-Bestätigung: Beim
     Absenden steht „Bitte bestätigen.“ darunter (feldpruefung), bis sie angehakt ist. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import type { HTMLInputAttributes } from "svelte/elements";
    import Icon from "#lib/components/ui/Icon.svelte";
    import { Feldpruefung } from "#lib/utils/feldpruefung.svelte.ts";

    interface Props extends HTMLInputAttributes {
        checked?: boolean;
        id: string;
        name?: string;
        label?: string;
        disabled?: boolean;
        children?: Snippet;
    }

    let {
        checked = $bindable(false),
        id,
        name,
        label,
        disabled = false,
        children,
        class: className = "",
        ...rest
    }: Props = $props();

    const pruefung = new Feldpruefung();
    $effect(() => {
        void checked;
        pruefung.nachpruefen();
    });
    const fehler = $derived(pruefung.meldung);
</script>

<label class="flex items-start gap-3 min-h-[48px] cursor-pointer group {disabled ? 'opacity-50 cursor-not-allowed' : ''} {className}">
    <div class="relative flex items-center justify-center shrink-0 w-6 h-6 mt-1">
        <input
            {id}
            {name}
            type="checkbox"
            bind:checked
            {disabled}
            {...rest}
            oninvalid={pruefung.ungueltig}
            aria-invalid={!!fehler}
            aria-describedby={fehler ? `${id}-error` : undefined}
            class="peer sr-only"
        />
        <!-- Kästchen nach M3: Rahmen on-surface-variant, angehakt primary, mit Fehler error -->
        <div class="absolute inset-0 w-full h-full rounded border-2 bg-transparent transition-all duration-150
            {fehler
                ? 'border-error peer-checked:bg-error peer-checked:border-error'
                : 'border-on-surface-variant group-hover:border-on-surface peer-checked:bg-primary peer-checked:border-primary'}
            peer-focus-visible:ring-2 peer-focus-visible:ring-primary peer-focus-visible:ring-offset-2 peer-focus-visible:ring-offset-surface
        "></div>
        <!-- Häkchen -->
        <div class="absolute inset-0 flex items-center justify-center opacity-0 peer-checked:opacity-100 transition-opacity pointer-events-none">
            <Icon name="check" groesse={18} class={fehler ? 'text-on-error' : 'text-on-primary'} />
        </div>
    </div>
    <div class="text-sm leading-relaxed transition-colors {fehler ? 'text-error font-medium' : 'text-on-surface'} {disabled ? '' : 'group-hover:text-on-surface-variant'}">
        {#if label}
            {label}
        {:else if children}
            {@render children()}
        {/if}
        {#if fehler}
            <span id={`${id}-error`} class="mt-1 block text-xs font-normal text-error animate-fade-in">{fehler}</span>
        {/if}
    </div>
</label>
