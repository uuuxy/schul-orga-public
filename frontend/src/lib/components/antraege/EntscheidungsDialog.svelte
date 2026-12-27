<!-- EntscheidungsDialog.svelte – genehmigen oder ablehnen, einen Antrag oder mehrere auf einmal.
     Die Begründung ist freiwillig; sie steht in der Mail an die Lehrkraft und im Verlauf. Entscheidet
     jemand anderes, während sie entsteht, sagt es der Dialog, und umgekehrt wird das nur bewusst. -->
<script lang="ts">
    import { untrack } from "svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Hinweis from "#lib/components/ui/Hinweis.svelte";
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";
    import { objections } from "#lib/components/inbox/inboxLogic.ts";
    import { TaskStatus, istOffen } from "#lib/types/domain.ts";
    import { STATUS_LABELS, type Task } from "#lib/models/task.ts";

    interface Props {
        status: "Approved" | "Rejected";
        antraege: Task[];
        laeuft: boolean;
        onentscheiden: (begruendung: string) => void;
        onclose: () => void;
    }

    let { status, antraege, laeuft, onentscheiden, onclose }: Props = $props();

    let begruendung = $state("");
    const id = $props.id();

    const verb = $derived(status === TaskStatus.Approved ? "genehmigen" : "ablehnen");
    const einer = $derived(antraege.length === 1 ? antraege[0] : null);
    const mail = $derived(`${einer ? "Die" : "Jede"} Lehrkraft bekommt eine Mail, darin steht auch Ihre Begründung.`);

    // Bei einem Antrag steht das schon auf der Seite dahinter, bei mehreren sähe man es nicht.
    const hinweise = $derived.by(() => {
        if (einer) return [];
        const wartend = antraege.filter((a) => a.status === TaskStatus.PendingApproval).length;
        const mitEinwand = antraege.filter((a) => objections(a).length > 0).length;
        const entschieden = antraege.filter((a) => !istOffen(a) && a.status !== status).length;
        return [
            wartend && `${wartend} davon ${wartend === 1 ? "wartet" : "warten"} noch auf eine Stelle.`,
            mitEinwand && `Zu ${mitEinwand} davon gibt es einen Einwand.`,
            entschieden && `${entschieden} davon ${entschieden === 1 ? "ist" : "sind"} bisher ${status === TaskStatus.Approved ? "abgelehnt" : "genehmigt"}.`,
        ].filter(Boolean);
    });

    // Wie der Antrag dastand, als der Dialog aufging.
    const anfangs = untrack(() => einer?.status);
    const inzwischen = $derived.by(() => {
        if (!einer || laeuft || istOffen(einer) || einer.status === anfangs) return "";
        if (einer.status === TaskStatus.Withdrawn) return "Die Lehrkraft hat den Antrag inzwischen zurückgezogen.";
        return `Jemand anderes hat den Antrag inzwischen ${STATUS_LABELS[einer.status].toLowerCase()}.`;
    });
    const nichtsZuTun = $derived(!!inzwischen && (einer?.status === status || einer?.status === TaskStatus.Withdrawn));
</script>

<Dialog
    titel={einer ? `Antrag ${verb}?` : `${antraege.length} Anträge ${verb}?`}
    text={[einer && `„${einer.title}“.`, mail, ...hinweise].filter(Boolean).join(" ")}
    onclose={() => !laeuft && onclose()}
    breit
>
    <form
        id="{id}-form"
        class="space-y-4"
        onsubmit={(e) => {
            e.preventDefault();
            if (!laeuft && !nichtsZuTun) onentscheiden(begruendung.trim());
        }}
    >
        {#if inzwischen}
            <Hinweis>{inzwischen}</Hinweis>
        {/if}
        <FloatingLabelTextarea
            id="{id}-begruendung"
            label="Begründung (freiwillig)"
            maxlength={1000}
            bind:value={begruendung}
        />
    </form>
    {#snippet aktionen()}
        <Button variant="text" onclick={onclose} disabled={laeuft}>Abbrechen</Button>
        <Button variant="text" type="submit" form="{id}-form" disabled={laeuft || nichtsZuTun}>
            {inzwischen && !nichtsZuTun ? `Trotzdem ${verb}` : status === TaskStatus.Approved ? "Genehmigen" : "Ablehnen"}
        </Button>
    {/snippet}
</Dialog>
