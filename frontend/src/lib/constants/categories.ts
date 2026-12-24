/**
 * categories.ts – Symbol und Erklärung der Antragsarten, die das Programm mitbringt. Die Schule kann
 * unter Einstellungen → Kategorien weitere anlegen; die haben nur ihren Namen.
 */
import type { IconName } from "#lib/components/ui/iconNamen.ts";

interface Antragsart {
    icon: IconName;
    text: string;
}

const ANTRAGSARTEN: Record<string, Antragsart> = {
    Tagesexkursion: { icon: "directions_bus", text: "Mit der Klasse den ganzen Tag unterwegs" },
    Klassenfahrt: { icon: "luggage", text: "Mehrere Tage unterwegs, das Formular ist ein PDF" },
    "Mitteilung an die Planung": { icon: "info", text: "Konferenz oder Teamsitzung, mit oder ohne Vertretung" },
    Raumänderung: { icon: "meeting_room", text: "Eine Stunde in einen anderen Raum legen" },
    Sonstiges: { icon: "more_horiz", text: "Alles, was zu keiner anderen Art passt" },
    Unterrichtsbesuch: { icon: "school", text: "Besuch bei einer LiV, mit Räumen und Beteiligten" },
    Unterrichtsgang: { icon: "directions_walk", text: "Unterricht an einem anderen Ort, für einige Stunden" },
    Veranstaltung: { icon: "event", text: "Konzert, Fest, Vortrag oder Projekttag" },
    Weihnachtsfeier: { icon: "celebration", text: "Feier einer Klasse mit Raum und Stunde" },
};

/** Kein Antrag im Programm, sondern ein PDF zum Ausfüllen; steht deshalb nicht in den Einstellungen. */
export const KLASSENFAHRT = "Klassenfahrt";

export const antragsart = (name: string): Antragsart => 
    Object.hasOwn(ANTRAGSARTEN, name) ? ANTRAGSARTEN[name] : { icon: "label", text: "" };
