<!--
    Button.svelte – die eine Button-Komponente des Projekts (M3-Nomenklatur).

    Varianten nach Material 3: filled (Hauptaktion), tonal (nachgeordnete
    Aktion auf Fläche), outlined (Alternative), text (leichteste Stufe),
    icon (nur Symbol, runde Trefferfläche). Die Stile liegen als btn-*-Klassen
    in styles/components.css, damit auch rohe <button> sie nutzen können;
    der M3-State-Layer kommt über die globale button-Regel automatisch dazu.

    type ist bewusst "button" als Vorgabe (kein versehentliches Form-Submit);
    type="submit" wird per Prop durchgereicht.
-->
<script lang="ts">
    import type { Snippet } from 'svelte';
    import type { HTMLButtonAttributes } from 'svelte/elements';

    type Variant = 'filled' | 'tonal' | 'outlined' | 'text' | 'icon';
    type Size = 'sm' | 'md';

    interface Props extends HTMLButtonAttributes {
        variant?: Variant;
        size?: Size;
        children: Snippet;
    }

    let {
        variant = 'filled',
        size = 'md',
        class: className = '',
        children,
        ...rest
    }: Props = $props();

    const variantClass: Record<Variant, string> = {
        filled: 'btn-primary',
        tonal: 'btn-tonal',
        outlined: 'btn-secondary',
        text: 'btn-text',
        icon: 'btn-icon'
    };

    const sizeClass = $derived(size === 'sm' && variant !== 'icon' ? 'btn-sm' : '');
</script>

<button type="button" {...rest} class="{variantClass[variant]} {sizeClass} {className}">
    {@render children()}
</button>
