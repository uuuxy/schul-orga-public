<!-- Mailhinweis.svelte – Gehen die E-Mails nicht hinaus, steht es über den Anträgen: Sonst wartet die
     Schulleitung auf Stellen, die von ihrer Anfrage nichts wissen. -->
<script lang="ts">
    import { onMount } from "svelte";
    import { neuLadenBei } from "#lib/api/live.svelte.ts";
    import { taskService } from "#lib/api/taskService.ts";
    import Hinweis from "#lib/components/ui/Hinweis.svelte";
    import type { Mailstau } from "#lib/models/api.gen.ts";
    import { formatDate } from "#lib/utils/date.ts";

    let stau = $state.raw<Mailstau | null>(null);

    /** Ohne Antwort bleibt stehen, was zuletzt galt. */
    async function laden(): Promise<void> {
        stau = await taskService.mailstau().catch(() => stau);
    }

    onMount(() => {
        void laden();
        return neuLadenBei("antraege", laden);
    });
</script>

{#if stau?.anzahl}
    <div class="shrink-0 px-4 pt-3 md:px-6">
        <Hinweis icon="mail" rolle="status">
            {stau.anzahl === 1 ? "Eine E-Mail geht nicht hinaus, sie" : `${stau.anzahl} E-Mails gehen nicht hinaus, die erste`}
            wartet seit {formatDate(stau.seit)} Uhr. Wer beteiligt ist, sieht neue Anfragen gerade nur unter „Meine Freigaben“.
            Bitte sagen Sie es der Person, die den Server betreut.
        </Hinweis>
    </div>
{/if}
