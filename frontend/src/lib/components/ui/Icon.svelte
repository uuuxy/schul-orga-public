<!--
     @component
     Ein Symbol aus Googles Material Symbols (Outlined), die eine Stelle, über die jedes Symbol der
     Oberfläche läuft. Schrift und Regeln stehen in styles/icons.css, die Namen in iconNamen.ts.
     Übernommen aus der Bibliothek (ui/Icon).

     Ohne `vorlesen` ist das Symbol Schmuck neben einem Text und für den Screenreader unsichtbar; mit
     `vorlesen` steht es für sich und trägt den Namen als Bild (M3, Icons, Accessibility: „Icon meaning
     should always be unambiguous and accessible for all users“).

     `groesse` nur, wo kein Bauteil die Größe vorgibt und 20 px nicht passen: 18 in einem kleinen
     Bedienelement oder neben kleiner Schrift (die Größe der Chips), 24 in Symbolknöpfen und neben
     einer Überschrift, 40 oder 48 für eine hervorgehobene Stelle, M3 (Icons, Optical sizes): „Use
     larger size 40dp–48dp symbols when primary actions need to be highlighted“.

     `imText` für ein Symbol mitten in einer Textzeile: so groß wie der Text und etwas tiefer, M3
     (Icons, Using Material Symbols with typography): „Use the same size for your Material Symbols and
     text“ und „Shift down the baseline of symbols to approximately 11.5% of the text size“.
     -->
<script lang="ts">
    import type { IconName } from "./iconNamen";

    interface Props {
        name: IconName;
        groesse?: 18 | 24 | 40 | 48;
        gefuellt?: boolean;
        imText?: boolean;
        vorlesen?: string;
        class?: string;
    }

    let { name, groesse, gefuellt = false, imText = false, vorlesen, class: klasse = "" }: Props = $props();
</script>

<span
    class="icon {klasse}"
    data-icon={name}
    data-gefuellt={gefuellt ? "" : undefined}
    data-im-text={imText ? "" : undefined}
    style:--icon-groesse={groesse ? `${groesse}px` : undefined}
    role={vorlesen ? "img" : undefined}
    aria-label={vorlesen}
    aria-hidden={vorlesen ? undefined : "true"}
></span>
