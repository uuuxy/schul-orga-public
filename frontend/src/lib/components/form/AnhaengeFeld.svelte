<!-- AnhaengeFeld.svelte – Dateien zum Antrag: wählen, sehen, wieder entfernen. Beim Bearbeiten
     stehen die gespeicherten Anhänge davor und zählen mit. -->
<script lang="ts">
    import Button from "#lib/components/ui/Button.svelte";
    import FormSection from "#lib/components/ui/FormSection.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import type { AntragsLogik } from "#lib/logic/antragsLogik.svelte.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";
    import { ACCEPT, MAX_ANHAENGE, dateienDazu } from "#lib/utils/upload.ts";

    let { form }: { form: AntragsLogik } = $props();
    let feld: HTMLInputElement;

    const liste = $derived([
        ...form.vorhandeneAnhaenge.map((anhang) => ({
            name: anhang.filename,
            entfernen: () => (form.vorhandeneAnhaenge = form.vorhandeneAnhaenge.filter((a) => a !== anhang)),
        })),
        ...form.dateien.map((datei) => ({
            name: datei.name,
            entfernen: () => (form.dateien = form.dateien.filter((d) => d !== datei)),
        })),
    ]);

    function gewaehlt(): void {
        const neue = [...(feld.files ?? [])];
        feld.value = "";
        const { dateien, meldung } = dateienDazu(form.dateien, neue, MAX_ANHAENGE - form.vorhandeneAnhaenge.length);
        form.dateien = dateien;
        if (meldung) toastState.addToast(meldung, "error");
    }
</script>

<div class={liste.length ? "" : "print:hidden"}>
    <FormSection title="Anhänge" icon="attach_file">
        {#if liste.length}
            <ul class="divide-y divide-outline-variant/60" aria-label="Anhänge">
                {#each liste as { name, entfernen }, i (`${i}-${name}`)}
                    <li class="flex min-h-12 items-center gap-3">
                        <Icon name="attach_file" groesse={24} class="text-on-surface-variant" />
                        <span class="min-w-0 flex-1 truncate text-sm text-on-surface">{name}</span>
                        <button type="button" class="btn-icon no-print" title="Entfernen" aria-label="{name} entfernen" onclick={entfernen}>
                            <Icon name="close" groesse={24} />
                        </button>
                    </li>
                {/each}
            </ul>
        {/if}
        <div class="no-print">
            <Button variant="outlined" onclick={() => feld.click()}><Icon name="add" /> Datei anhängen</Button>
            <input bind:this={feld} type="file" multiple accept={ACCEPT} onchange={gewaehlt} class="hidden" aria-label="Dateien anhängen" />
        </div>
    </FormSection>
</div>
