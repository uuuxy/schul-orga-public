<!-- SchrittSonstiges.svelte – Klassenleitung, AGs, Aufsichten, Stundenplan und ein Hinweis, den nur
     die Schulleitung liest (dort auch „bitte nicht …“, nie in der Matrix). -->
<script lang="ts">
    import SegmentedToggle from "#lib/components/common/SegmentedToggle.svelte";
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";
    import { KLASSENLEITUNG } from "./anzeige";
    import type { Einsatzwuensche } from "./useEinsatzwuensche.svelte";

    let { ew }: { ew: Einsatzwuensche } = $props();
    const speichern = () => void ew.speichereSonstiges();
</script>

<div class="max-w-xl space-y-6">
    <fieldset disabled={ew.readOnly}>
        <legend class="mb-2 text-base font-medium text-on-surface">Klassenleitung</legend>
        <SegmentedToggle options={KLASSENLEITUNG} bind:value={ew.sonstiges.klassenleitung} onchange={speichern} />
    </fieldset>
    <FloatingLabelTextarea id="ags" label="AGs, die Sie anbieten möchten" rows={2} maxlength={2000}
        bind:value={ew.sonstiges.ags} disabled={ew.readOnly} onblur={speichern} />
    <FloatingLabelTextarea id="aufsichten" label="Wünsche zu Aufsichten" rows={2} maxlength={2000}
        bind:value={ew.sonstiges.aufsichten} disabled={ew.readOnly} onblur={speichern} />
    <FloatingLabelTextarea id="stundenplan" label="Wünsche zum Stundenplan" rows={2} maxlength={2000}
        hint="Etwa ein freier Tag oder kein Nachmittagsunterricht."
        bind:value={ew.sonstiges.stundenplan} disabled={ew.readOnly} onblur={speichern} />
    <FloatingLabelTextarea id="hinweis" label="Hinweis an die Schulleitung" rows={3} maxlength={2000}
        hint="Liest nur die Schulleitung, nicht das Kollegium. Auch Platz für „bitte nicht …“."
        bind:value={ew.sonstiges.hinweis} disabled={ew.readOnly} onblur={speichern} />
</div>
