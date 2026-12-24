<!-- EntscheidungsDialog.svelte – genehmigen oder ablehnen, einen Antrag oder mehrere auf einmal.
     Die Begründung ist freiwillig; sie steht in der Mail an die Lehrkraft und im Verlauf. -->
<script lang="ts">
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";
    import { objections } from "#lib/components/inbox/inboxLogic.ts";
    import { TaskStatus } from "#lib/types/domain.ts";
    import type { Task } from "#lib/models/task.ts";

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
        return [
            wartend && `${wartend} davon ${wartend === 1 ? "wartet" : "warten"} noch auf eine Stelle.`,
            mitEinwand && `Zu ${mitEinwand} davon gibt es einen Einwand.`,
        ].filter(Boolean);
    });
</script>

<Dialog
    titel={einer ? `Antrag ${verb}?` : `${antraege.length} Anträge ${verb}?`}
    text={[einer && `„${einer.title}“.`, mail, ...hinweise].filter(Boolean).join(" ")}
    onclose={() => !laeuft && onclose()}
    breit
>
    <form
        id="{id}-form"
        onsubmit={(e) => {
            e.preventDefault();
            if (!laeuft) onentscheiden(begruendung.trim());
        }}
    >
        <FloatingLabelTextarea
            id="{id}-begruendung"
            label="Begründung (freiwillig)"
            maxlength={1000}
            bind:value={begruendung}
        />
    </form>
    {#snippet aktionen()}
        <Button variant="text" onclick={onclose} disabled={laeuft}>Abbrechen</Button>
        <Button variant="text" type="submit" form="{id}-form" disabled={laeuft}>
            {status === TaskStatus.Approved ? "Genehmigen" : "Ablehnen"}
        </Button>
    {/snippet}
</Dialog>
