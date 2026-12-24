<!-- AnhangListe.svelte – die Anhänge eines Antrags als Chips; jeder öffnet seine Datei in einem
     neuen Tab. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import type { Attachment } from "#lib/models/task.ts";

    let { anhaenge }: { anhaenge: Attachment[] } = $props();
</script>

<ul class="flex flex-wrap gap-x-2 gap-y-4" aria-label="Anhänge">
    {#each anhaenge as anhang (anhang.id)}
        <li class="min-w-0">
            <a href={anhang.url} target="_blank" rel="noopener noreferrer" class="m3-chip max-w-full no-underline">
                <Icon name={anhang.file_type.startsWith("image/") ? "image" : "attach_file"} class="text-primary" />
                <span class="truncate">{anhang.filename}</span>
            </a>
        </li>
    {/each}
</ul>
