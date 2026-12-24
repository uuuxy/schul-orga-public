/** angaben.ts – was eine Lehrkraft außer ihren Wünschen angegeben hat, als Zeilen für das Cockpit. */
import type { Einsatzwuensche } from "#lib/models/api.gen.ts";
import { formatDate } from "#lib/utils/date.ts";
import { klassenleitungText } from "./assistent/anzeige";
import { stundenText } from "./stundenText";

/** Name und Wert je Zeile; was leer ist, fehlt. Ohne Angaben gibt es keine Zeilen. */
export function angabenZeilen(a: Einsatzwuensche | undefined): [string, string][] {
    if (!a) return [];
    const reduzierung = a.reduzierung > 0 ? `${stundenText(a.reduzierung)} Std.${a.grund ? ` (${a.grund})` : ""}` : a.grund;
    const zeilen: [string, string][] = [
        ["Reduzierung", reduzierung],
        ["Klassenleitung", a.klassenleitung && klassenleitungText(a.klassenleitung)],
        ["AGs", a.ags],
        ["Aufsichten", a.aufsichten],
        ["Stundenplan", a.stundenplan],
        ["Hinweis", a.hinweis],
        ["Abgegeben", a.abgegeben_am ? formatDate(a.abgegeben_am, false) : "noch nicht"],
    ];
    return zeilen.map(([name, wert]): [string, string] => [name, wert.trim()]).filter(([, wert]) => wert !== "");
}
