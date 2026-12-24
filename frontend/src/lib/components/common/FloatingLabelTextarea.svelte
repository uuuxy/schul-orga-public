<!-- FloatingLabelTextarea.svelte – Textbereich mit schwebendem Label; Rahmen, Hilfstext und Fehler bringt FormFieldWrapper mit. -->
<script lang="ts">
    import type { HTMLTextareaAttributes } from "svelte/elements";
    import FormFieldWrapper from "./FormFieldWrapper.svelte";

    let {
        id,
        label,
        value = $bindable(""),
        required = false,
        placeholder = " ",
        rows = 3,
        maxlength = undefined,
        disabled = false,
        error = undefined,
        showCounter = false,
        hint = undefined,
        class: className = "",
        ...rest
    }: {
        id: string;
        label: string;
        value?: string | null;
        required?: boolean;
        placeholder?: string;
        rows?: number;
        maxlength?: number;
        disabled?: boolean;
        error?: string;
        showCounter?: boolean;
        hint?: string;
        class?: string;
    } & HTMLTextareaAttributes = $props();

    let currentLength = $derived(value?.length ?? 0);
</script>

<FormFieldWrapper
    {id}
    {label}
    {value}
    {required}
    {error}
    {hint}
    {showCounter}
    {maxlength}
    {currentLength}
    {disabled}
    class={className}
>
    {#snippet children(aria)}
        <textarea
            {id}
            name={id}
            {rows}
            {required}
            {maxlength}
            {disabled}
            placeholder={placeholder && placeholder.trim() !== "" ? placeholder : " "}
            bind:value
            {...rest}
            class="peer block w-full bg-transparent px-3 py-3 text-base text-on-surface transition-colors duration-150 resize-none focus:outline-none disabled:cursor-not-allowed placeholder-transparent focus:placeholder-outline-variant"
            {...aria}
        ></textarea>
    {/snippet}
</FormFieldWrapper>
