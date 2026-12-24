<!-- FloatingLabelInput.svelte – Eingabefeld mit schwebendem Label; Rahmen, Hilfstext und Fehler bringt FormFieldWrapper mit. -->
<script lang="ts">
    import type { HTMLInputAttributes } from "svelte/elements";
    import FormFieldWrapper from "./FormFieldWrapper.svelte";

    let {
        id,
        label,
        value = $bindable(""),
        type = "text",
        required = false,
        pattern = undefined,
        min = undefined,
        max = undefined,
        maxlength = undefined,
        step = undefined,
        autocomplete = undefined,
        readonly = false,
        disabled = false,
        error = undefined,
        placeholder = " ",
        regel = undefined,
        showCounter = false,
        hint = undefined,
        suffix = undefined,
        musterMeldung = undefined,
        class: className = "",
        ...rest
    }: {
        id: string;
        label: string;
        value?: string | number | null;
        type?: HTMLInputAttributes["type"];
        required?: boolean;
        pattern?: string;
        min?: string | number;
        max?: string | number;
        maxlength?: string | number;
        step?: string | number;
        autocomplete?: HTMLInputAttributes["autocomplete"];
        readonly?: boolean;
        disabled?: boolean;
        error?: string;
        placeholder?: string;
        /** Eine eigene Regel: der Satz, solange sie verletzt ist. So geht das Formular nicht ab. */
        regel?: string;
        showCounter?: boolean;
        hint?: string;
        /** Endung im Feld, etwa „€“ (M3: suffix text), sichtbar sobald aktiv oder gefüllt. */
        suffix?: string;
        /** Meldung am Feld, wenn die Eingabe nicht zu pattern passt, etwa „Bitte einen Betrag wie 12,50 eingeben.“ */
        musterMeldung?: string;
        class?: string;
    } & HTMLInputAttributes = $props();

    let inputElement: HTMLInputElement;
    /** Die Eingabe endet vor der Endung, gleich wie lang sie ist. */
    let endungBreite = $state(0);

    let currentLength = $derived(
        typeof value === "string" ? value.length : String(value ?? "").length,
    );

    export function focus() {
        inputElement?.focus();
    }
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
    {regel}
    {readonly}
    {disabled}
    {musterMeldung}
    forceFloating={type === "date" || type === "time"}
    class={className}
>
    {#snippet children(aria)}
        <input
            bind:this={inputElement}
            {id}
            name={id}
            {type}
            {required}
            {pattern}
            {min}
            {max}
            {maxlength}
            {step}
            {autocomplete}
            {readonly}
            {disabled}
            placeholder={placeholder && placeholder.trim() !== "" ? placeholder : " "}
            bind:value
            {...rest}
            {@attach (feld: HTMLInputElement) => feld.setCustomValidity(regel ?? "")}
            onclick={(e: MouseEvent & { currentTarget: EventTarget & HTMLInputElement }) => {
                if (e.currentTarget && type === "date" && "showPicker" in e.currentTarget) {
                    e.currentTarget.showPicker();
                }
                rest.onclick?.(e);
            }}
            {...aria}
            style:padding-right={suffix ? `${endungBreite + 16}px` : undefined}
            class="peer block w-full bg-transparent border-none px-3 py-3 text-base text-on-surface transition-colors duration-150 focus:outline-none disabled:cursor-not-allowed placeholder-transparent focus:placeholder-outline-variant"
        />
        {#if suffix}
            <span
                bind:offsetWidth={endungBreite}
                class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-base text-on-surface-variant opacity-0 transition-opacity peer-focus:opacity-100 peer-[:not(:placeholder-shown)]:opacity-100"
                >{suffix}</span
            >
        {/if}
    {/snippet}
</FormFieldWrapper>
