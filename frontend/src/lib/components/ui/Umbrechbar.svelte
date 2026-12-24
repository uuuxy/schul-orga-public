<!-- Umbrechbar.svelte – Text mit Umbruchstellen vor @ und Punkt, wie man Adressen umbricht
     („anna.berg“ / „@gymnasium-musterstadt.example“ statt „anna.berg@gym“ / „nasium-musterstadt.example“).
     <wbr> ändert nichts am Text: Kopieren und Suchen sehen ihn unverändert. Passt ein Teil
     trotzdem nicht, bricht er mit wrap-anywhere irgendwo, statt abgeschnitten zu werden. -->
<script lang="ts">
    let { text }: { text: string } = $props();
    // Vor jedem @ und vor einem Punkt mitten im Wort; „Stellv. Schulleitung“ bricht am Leerzeichen.
    const teile = $derived(text.split(/(?=@|\.\S)/));
</script>

<span class="wrap-anywhere">{#each teile as teil, i (i)}{#if i > 0}<wbr />{/if}{teil}{/each}</span>
