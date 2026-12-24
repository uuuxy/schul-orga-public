<!-- Zahlenzelle.svelte – ein Zahlenfeld der Zahlentabelle: nur Ziffern, 0 steht leer da. Das Feld ist
     48 px hoch und eckig, damit der Finger es trifft; der Rahmen darin ist kleiner. -->
<script lang="ts">
    interface Props {
        /** Für Screenreader, etwa „Chemie, Leistungskurse“. */
        name: string;
        stellen: number;
        wert: number;
        hoechstens?: number;
        /** Steht blass im leeren Feld. */
        ersatz?: string;
    }

    let { name, stellen, wert = $bindable(), hoechstens = Infinity, ersatz = "" }: Props = $props();
</script>

<td class="p-0 text-center">
    <span class="m3-textfeld relative mx-1 inline-block align-middle">
        <input
            type="text" inputmode="numeric" autocomplete="off" data-zelle
            aria-label={name} maxlength={stellen} placeholder={ersatz}
            bind:value={() => wert || "", (text) => (wert = Math.min(Number(String(text).replace(/\D/g, "")), hoechstens))}
            onfocus={(e) => e.currentTarget.select()}
            class="peer block h-12 w-14 bg-transparent text-center text-base tabular-nums text-on-surface placeholder:text-on-surface-variant focus:outline-none"
        />
        <span aria-hidden="true" class="pointer-events-none absolute inset-x-0 inset-y-1 rounded-lg border border-outline-variant peer-hover:border-on-surface peer-focus:border-2 peer-focus:border-primary"></span>
    </span>
</td>
