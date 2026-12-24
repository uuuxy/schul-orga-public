/**
 * ablaufTexte.ts – was die Planungsseite über jeden Schritt sagt: sein Zustand (für das Symbol)
 * und ein Satz mit den Zahlen dazu.
 */
import type { Ablauf, Klassengruppe, Kursjahrgang, LehrkraftMitAngaben } from "#lib/models/api.gen.ts";
import { daysUntil, todayISO } from "#lib/utils/taskDate.ts";
import { branchDisplayNames } from "../zweige";

export type Zustand = "offen" | "laeuft" | "fertig";
export interface Stand { zustand: Zustand; text: string }

const zahl = (n: number) => n.toLocaleString("de-DE");
const datum = (iso: string) => new Date(iso).toLocaleDateString("de-DE", { dateStyle: "long" });
const zeit = (iso: string) => new Date(iso).toLocaleString("de-DE", { dateStyle: "long", timeStyle: "short" });

/** „1 Klasse“, „62 Klassen“ */
export const anzahl = (n: number, eine: string, viele: string) => `${zahl(n)} ${n === 1 ? eine : viele}`;

/** Wie viele Kurse ein Jahrgang der Oberstufe hat, die Tutorien eingerechnet. */
export const kursanzahl = (j: Kursjahrgang) => j.kurse.reduce((n, k) => n + k.kurse + k.leistungskurse, 0);

/** „Kurse in 18 Fächern“ */
export function kursText(j: Kursjahrgang): string {
    const faecher = j.kurse.filter((k) => k.kurse + k.leistungskurse > 0).length;
    return faecher === 0 ? "Noch keine Kurse" : `Kurse in ${anzahl(faecher, "Fach", "Fächern")}`;
}

/** „Jahrgang 5, Gymnasialzweig“ */
export const gruppenName = (g: Klassengruppe) => `Jahrgang ${g.jahrgang}, ${branchDisplayNames[g.zweig] ?? g.zweig}`;

export const hatAbgegeben = (l: LehrkraftMitAngaben) => l.abgegeben_am !== null;
const teilweise = (n: number, von: number): Zustand => (n === 0 ? "offen" : n < von ? "laeuft" : "fertig");

export function klassenStand(a: Ablauf): Stand {
    if (a.klassen + a.kurse === 0) return { zustand: "offen", text: "Noch keine Klassen. Ohne sie bleibt das Cockpit leer." };
    const mitStunden = (was: string) => `${was} mit ${zahl(a.stunden_bedarf)} Stunden in der Woche`;
    const klassen = anzahl(a.klassen, "Klasse", "Klassen"), kurse = anzahl(a.kurse, "Kurs", "Kurse");
    if (a.kurse === 0) return { zustand: "laeuft", text: `${mitStunden(klassen)}. Die Oberstufe hat noch keine Kurse.` };
    if (a.klassen === 0) return { zustand: "laeuft", text: `${mitStunden(kurse)}. Klassen gibt es noch keine.` };
    return { zustand: "fertig", text: mitStunden(`${klassen} und ${kurse}`) };
}

export function faecherStand(a: Ablauf): Stand {
    const mitFach = a.lehrkraefte.filter((l) => l.faecher.length > 0).length;
    return {
        zustand: teilweise(mitFach, a.lehrkraefte.length),
        text: `Bei ${mitFach} von ${a.lehrkraefte.length} Lehrkräften sind Fächer eingetragen`
    };
}

export function abfrageStand(a: Ablauf, jetzt = new Date()): Stand {
    const { laeuft, frist } = a.abfrage;
    if (laeuft) return { zustand: "laeuft", text: "Läuft, Lehrkräfte können ihre Einsatzwünsche eintragen" };
    if (!frist) return { zustand: "offen", text: "Noch nicht gestartet" };
    return { zustand: "fertig", text: new Date(frist) < jetzt ? `Beendet seit ${datum(frist)}` : "Vor der Frist beendet" };
}

/** Der letzte Tag der Abfrage für ein Datumsfeld, in Ortszeit. */
export const fristTag = (frist: string) => todayISO(new Date(frist));

/** „15. Januar 2027, noch 26 Tage“ */
export function fristText(frist: string, jetzt = new Date()): string {
    const tage = daysUntil(fristTag(frist), jetzt);
    return `${datum(frist)}, ${tage <= 0 ? "endet heute" : `noch ${anzahl(tage, "Tag", "Tage")}`}`;
}

export function abgabenStand(a: Ablauf): Stand {
    const abgegeben = a.lehrkraefte.filter(hatAbgegeben).length;
    return {
        zustand: teilweise(abgegeben, a.lehrkraefte.length),
        text: `${abgegeben} von ${a.lehrkraefte.length} Lehrkräften haben abgegeben`
    };
}

export function cockpitStand(a: Ablauf): Stand {
    if (a.stunden_bedarf === 0) return { zustand: "offen", text: "Zuerst die Klassen anlegen" };
    return {
        zustand: teilweise(a.stunden_verteilt, a.stunden_bedarf),
        text: `${zahl(a.stunden_verteilt)} von ${zahl(a.stunden_bedarf)} Stunden verteilt`
    };
}

export function veroeffentlichungStand(a: Ablauf): Stand {
    return a.veroeffentlicht_am
        ? { zustand: "fertig", text: `Seit ${zeit(a.veroeffentlicht_am)} sehen alle Lehrkräfte ihre Zuteilungen` }
        : { zustand: "offen", text: "Lehrkräfte sehen ihre Zuteilungen noch nicht" };
}

export function fortschreibenStand(a: Ablauf): Stand {
    return a.folgejahr_klassen > 0
        ? { zustand: "fertig", text: `${a.folgejahr} hat ${anzahl(a.folgejahr_klassen, "Klasse", "Klassen")}` }
        : { zustand: "offen", text: `Für ${a.folgejahr} gibt es noch keine Klassen` };
}

/** An wen eine Mail ginge, und wie viele davon keine Adresse haben. */
export function empfaenger(lehrkraefte: LehrkraftMitAngaben[]): { mitAdresse: number; ohne: number } {
    const mitAdresse = lehrkraefte.filter((l) => l.email !== "").length;
    return { mitAdresse, ohne: lehrkraefte.length - mitAdresse };
}

export function empfaengerText(lehrkraefte: LehrkraftMitAngaben[]): string {
    const { mitAdresse, ohne } = empfaenger(lehrkraefte);
    const geht = `Geht an ${anzahl(mitAdresse, "Lehrkraft", "Lehrkräfte")}.`;
    return ohne > 0 ? `${geht} ${ohne} ohne E-Mail-Adresse ${ohne === 1 ? "bekommt" : "bekommen"} keine.` : geht;
}
