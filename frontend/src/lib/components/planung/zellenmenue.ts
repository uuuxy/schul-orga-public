/**
 * zellenmenue.ts – was ein Klick auf eine Zelle der Matrix anbietet. Schulleitung: zuteilen, ohne
 * ziehen zu müssen, Zuteilungen entfernen, das Dossier der Lehrkräfte darin. Alle anderen: den eigenen Wunsch mit seiner Stufe.
 */
import type { AusloeserAttribute, MenueEintrag } from "#lib/components/ui/Menue.svelte";
import { PRIORITAETEN, prioritaetWort, type Prioritaet } from "./prioritaet";
import type { ZellenEintrag } from "./zellenEintraege";

/** Nur die Zelle, um die es gerade geht, trägt die id: An ihr richtet sich das Menü aus. */
export type ZellenmenueAttribute = Omit<AusloeserAttribute, "id"> & { id?: string };

export function zuteilungsmenue(
    eintraege: ZellenEintrag[],
    tun: { zuteilen: (kuerzel: string) => void; andere: () => void; entfernen: (eintrag: ZellenEintrag) => void; dossier: (kuerzel: string) => void }
): MenueEintrag[] {
    // Was der Vorschlag nur zeigt, hat noch keine Nummer: Es lässt sich von Hand festlegen.
    const wuensche = eintraege.filter((e) => !e.zuteilung?.id);
    const zugeteilt = eintraege.filter((e) => e.zuteilung?.id);
    return [
        ...wuensche.map((e) => ({ label: `${e.kuerzel} zuteilen (${prioritaetWort(e.prio)})`, aktion: () => tun.zuteilen(e.kuerzel) })),
        { label: "Andere Lehrkraft zuteilen …", trenner: wuensche.length > 0, aktion: tun.andere },
        ...zugeteilt.map((e, i) => ({ label: `Zuteilung von ${e.kuerzel} entfernen`, trenner: i === 0, aktion: () => tun.entfernen(e) })),
        ...eintraege.map((e, i) => ({ label: `Dossier von ${e.kuerzel}`, trenner: i === 0, aktion: () => tun.dossier(e.kuerzel) })),
    ];
}

export function wunschmenue(stufe: number | null, tun: { waehlen: (stufe: Prioritaet) => void; loeschen: () => void }): MenueEintrag[] {
    return [
        ...PRIORITAETEN.map((p) => ({ label: p.wort, gewaehlt: stufe === p.stufe, aktion: () => tun.waehlen(p.stufe) })),
        ...(stufe === null ? [] : [{ label: "Wunsch löschen", trenner: true, aktion: tun.loeschen }]),
    ];
}
