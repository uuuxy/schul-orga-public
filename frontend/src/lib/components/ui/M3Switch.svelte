<!-- M3Switch.svelte – Schalter nach M3. Die Beschriftung trägt die 48-Pixel-Tippfläche (.tippflaeche),
     auch wenn sie einzeilig niedriger ist oder zweizeilig knapp darunter. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import type { HTMLInputAttributes } from "svelte/elements";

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
</script>

<label class="tippflaeche flex items-center gap-3 cursor-pointer group {disabled ? 'opacity-50 cursor-not-allowed' : ''} {className}">
    <div class="relative flex items-center shrink-0 w-11 h-6">
        <input
            {id}
            {name}
            type="checkbox"
            role="switch"
            bind:checked
            {disabled}
            {...rest}
            class="peer sr-only"
        />
        <!-- Pille -->
        <div class="absolute inset-0 rounded-full transition-colors duration-200 ease-in-out bg-surface-container-highest peer-checked:bg-primary peer-focus-visible:ring-2 peer-focus-visible:ring-primary peer-focus-visible:ring-offset-2 peer-focus-visible:ring-offset-surface"></div>
        <!-- Kreis -->
        <div class="absolute left-1 top-1 w-4 h-4 bg-outline rounded-full transition-transform duration-200 ease-in-out peer-checked:translate-x-5 peer-checked:bg-on-primary pointer-events-none"></div>
    </div>
    <div class="text-sm leading-relaxed text-on-surface transition-colors {disabled ? '' : 'group-hover:text-on-surface-variant'}">
        {#if label}
            {label}
        {:else if children}
            {@render children()}
        {/if}
    </div>
</label>
