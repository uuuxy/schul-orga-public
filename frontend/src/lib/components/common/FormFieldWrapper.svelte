<!-- FormFieldWrapper.svelte – Zentraler Wrapper für MD3 Formularfelder. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import CharacterCounter from "./CharacterCounter.svelte";
    import { Feldpruefung, type FehlerAria } from "#lib/utils/feldpruefung.svelte.ts";

    interface Props {
        id: string;
        label: string;
        value: unknown;
        required?: boolean;
        /** Ein Fehler von außen, etwa eine gescheiterte Speicherung: steht sofort da. */
        error?: string;
        /** Eine eigene Regel, leer, solange sie erfüllt ist: steht ab dem Verlassen des Feldes da. */
        regel?: string;
        /** Ein kurzer Satz unter dem Feld (M3 Supporting text); ein Fehler steht an seiner Stelle. */
        hint?: string;
        showCounter?: boolean;
        maxlength?: number | string;
        currentLength?: number;
        readonly?: boolean;
        disabled?: boolean;
        forceFloating?: boolean;
        /** Meldung am Feld, wenn die Eingabe nicht zu pattern passt. */
        musterMeldung?: string;
        /** Das Eingabeelement; es bekommt aria-invalid und aria-describedby für den Fehler. */
        children: Snippet<[FehlerAria]>;
        class?: string;
    }

    let {
        id,
        label,
        value,
        required = false,
        error,
        regel = "",
        hint,
        showCounter = false,
        maxlength,
        currentLength = 0,
        readonly = false,
        disabled = false,
        forceFloating = false,
        musterMeldung,
        children,
        class: className = ""
    }: Props = $props();

    // Pflicht und Format prüft der Browser, die Meldung zeigt das Feld (feldpruefung).
    const pruefung = new Feldpruefung(() => musterMeldung);
    $effect(() => {
        void value;
        void required;
        pruefung.nachpruefen();
    });

    // Was der Browser prüft (Pflicht, Format, beim Absenden auch die eigene Regel), kommt aus pruefung.
    let verlassen = $state(false);
    let fehler = $derived(error || (verlassen && regel) || pruefung.meldung);
    let showError = $derived(!!fehler);
    let aria = $derived<FehlerAria>({
        "aria-invalid": showError,
        "aria-describedby": showError ? `${id}-error` : hint ? `${id}-hinweis` : undefined,
    });
    
    // Prüfen, ob das Label "oben" sein muss
    let isFloating = $derived(
        forceFloating || (value !== undefined && value !== null && String(value) !== "")
    );
</script>

<!-- group/feld: Der Rahmen hört nur auf den Fokus in diesem Feld, nicht auf eine Zeile drumherum,
     die auch group heißt; group allein bleibt für Bausteine im Feld (Pfeil der Kategorie-Auswahl). -->
<div class="m3-textfeld group group/feld relative isolate w-full {className}" oninvalidcapture={pruefung.ungueltig} onfocusout={() => (verlassen = true)}>
    <div class="relative flex flex-col {disabled ? 'opacity-50 cursor-not-allowed' : ''}">
        <!-- Das eigentliche Eingabefeld (Input, Select, Textarea); es trägt die Klasse peer. -->
        {@render children(aria)}

        <!-- Der Rahmen (M3 Outlined): ein fieldset, dessen legend die Aussparung für die schwebende
             Beschriftung schneidet, wie der Notch in Googles material-web. Vorher deckte ein Kasten in
             bg-surface den Rahmen ab und stand auf jedem anderen Grund hell da, auch hinter der
             ruhenden Beschriftung. Er liegt über dem Feld und verschiebt beim Fokus nichts. -->
        <fieldset
            aria-hidden="true"
            class="pointer-events-none absolute inset-x-0 -top-[5px] bottom-0 m-0 min-w-0 rounded-lg border pr-2 pl-[11px] transition-colors duration-150
                   group-focus-within/feld:border-2 group-focus-within/feld:pl-[10px]
                   {showError ? 'border-error' : readonly ? 'border-outline-variant/50' : 'border-outline-variant group-focus-within/feld:border-primary'}
                   peer-focus:[&>legend]:max-w-full peer-[:not(:placeholder-shown)]:[&>legend]:max-w-full peer-[:-webkit-autofill]:[&>legend]:max-w-full"
        >
            <!-- Schrift wie die schwebende Beschriftung: text-base, auf drei Viertel verkleinert. -->
            <legend class="invisible block h-[11px] w-auto overflow-hidden p-0 text-[length:calc(var(--text-base)*0.75)] tracking-[calc(var(--text-base--letter-spacing)*0.75)] leading-none whitespace-nowrap transition-[max-width] duration-100 {isFloating ? 'max-w-full' : 'max-w-[0.01px]'}">
                <span class="px-1">{label}{required ? " *" : ""}</span>
            </legend>
        </fieldset>

        <!-- Einheitliches Floating Label: ruhend im Feld, schwebend in der Aussparung, ohne eigenen Grund. -->
        <label
            for={id}
            class="absolute left-3 top-3 z-10 origin-left transform px-1 text-base transition-all duration-200 pointer-events-none truncate max-w-[calc(100%-1.5rem)]
                   {isFloating ? '-translate-y-6 scale-75' : 'peer-focus:-translate-y-6 peer-focus:scale-75'}
                   /* Fallback für nativen Placeholder/Autofill */
                   peer-[:not(:placeholder-shown)]:-translate-y-6 peer-[:not(:placeholder-shown)]:scale-75
                   peer-[:-webkit-autofill]:-translate-y-6 peer-[:-webkit-autofill]:scale-75
                   {showError 
                        ? 'text-error' 
                        : 'text-on-surface-variant group-focus-within/feld:text-primary'}"
        >
            {label}{required ? " *" : ""}
        </label>
    </div>

    <!-- Unter dem Feld: der Fehler oder der Hinweis, rechts der Zähler. -->
    {#if showError || hint || (showCounter && maxlength !== undefined)}
        <div class="flex justify-between items-start gap-4 mt-1 px-4">
            {#if showError}
                <span id={`${id}-error`} class="text-xs text-error animate-fade-in">{fehler}</span>
            {:else}
                <span id={`${id}-hinweis`} class="text-xs text-on-surface-variant">{hint ?? ""}</span>
            {/if}
            {#if showCounter && maxlength !== undefined}
                <CharacterCounter current={currentLength} max={Number(maxlength)} />
            {/if}
        </div>
    {/if}
</div>
