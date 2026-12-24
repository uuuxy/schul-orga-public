<!-- WishMatrixOverlays.svelte – was sich im Cockpit über die Matrix legt: Kurzinfo, offene Stunden,
     Dossier, die Lehrkräfte als Blatt (schmale Bildschirme) und „Lehrkraft zuteilen“. -->
<script lang="ts">
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import LehrkraefteBlatt from "./LehrkraefteBlatt.svelte";
    import LehrkraftDossier from "./LehrkraftDossier.svelte";
    import LehrkraftKurzinfo from "./LehrkraftKurzinfo.svelte";
    import type { Zelle } from "./lehrkraefte";
    import StundenUebersicht from "./StundenUebersicht.svelte";
    import { stundenText } from "./stundenText";
    import type { createWishMatrixLogic } from "./useWishMatrix.svelte";

    let { vm }: { vm: ReturnType<typeof createWishMatrixLogic> } = $props();

    function beschreibung({ classId, subjectId }: Zelle): string {
        const fach = matrixState.subjects.find((f) => f.id === subjectId)?.name ?? "";
        const klasse = matrixState.classes.find((k) => k.id === classId)?.name ?? "";
        const stunden = matrixState.stundenIn(classId, subjectId);
        return `${fach}, ${klasse}${stunden > 0 ? ` · ${stundenText(stunden)} Std.` : ""}`;
    }

    function teileZu(kuerzel: string): void {
        const ziel = vm.zuteilenIn;
        vm.zuteilenIn = null;
        if (ziel) void matrixState.teileZu(ziel.classId, ziel.subjectId, kuerzel);
    }
</script>

{#if vm.kurzinfo}
    <LehrkraftKurzinfo {...vm.kurzinfo} />
{/if}

{#if vm.uebersichtOffen}
    <StundenUebersicht onclose={() => (vm.uebersichtOffen = false)} />
{/if}

{#if vm.isAdmin && vm.schmal && vm.leisteOffen}
    <LehrkraefteBlatt titel="Lehrkräfte" text="Zugeteilte Stunden und Soll" onclose={() => (vm.leisteOffen = false)}
        onwaehle={(kuerzel) => { vm.leisteOffen = false; vm.handleBadgeClick(kuerzel); }} />
{/if}

{#if vm.zuteilenIn}
    <LehrkraefteBlatt titel="Lehrkraft zuteilen" text={beschreibung(vm.zuteilenIn)} zelle={vm.zuteilenIn}
        ohne={matrixState.zuteilungenIn(vm.zuteilenIn.classId, vm.zuteilenIn.subjectId).map((z) => z.user_kuerzel)}
        onclose={() => (vm.zuteilenIn = null)}
        onwaehle={teileZu} />
{/if}

<LehrkraftDossier kuerzel={vm.selectedTeacherForSidebar} isOpen={vm.isSidebarOpen} onclose={() => (vm.isSidebarOpen = false)} />
