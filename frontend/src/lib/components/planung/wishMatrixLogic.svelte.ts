/**
 * wishMatrixLogic.svelte.ts – welche Klassen und Fächer die Matrix zeigt und was darin noch offen ist.
 */
import type { Class, Subject } from "#lib/models/api.gen.ts";
import { gleichbleibend } from "#lib/state/eintraege.ts";
import { matrixState } from "#lib/state/matrixState.svelte.ts";
import { kursspalten } from "./kursspalten";
import { mitStunden, stundenzellen, summen } from "./offeneStunden";
import { Klassenfilter } from "./klassenfilter.svelte";

export function createMatrixLogic(getNurMeineFaecher: () => boolean, getKlassenfilter: () => Klassenfilter | undefined) {
    // Zweig und Jahrgang: Bringt der Assistent seinen Filter mit, gilt der, sonst ein eigener (Cockpit).
    const eigenerFilter = new Klassenfilter();
    const klassenfilter = $derived(getKlassenfilter() ?? eigenerFilter);
    let filterFach = $state("Alle");

    function passtZurAuswahl(fach: Subject): boolean {
        if (filterFach !== "Alle") return fach.id === filterFach;
        if (fach.is_special_role) return true; // Klassenleitung kann jede Lehrkraft übernehmen
        return !getNurMeineFaecher() || matrixState.meineFaecher.some((f) => f.id === fach.id);
    }

    const belegt = (klasse: number, fach: string) => matrixState.wuenscheIn(klasse, fach).length + matrixState.zuteilungenIn(klasse, fach).length > 0;
    const gezeigt = $derived(mitStunden(klassenfilter.klassen, matrixState.subjects.filter(passtZurAuswahl), matrixState.stundenIn, belegt));
    // Ein Wunsch mehr ändert fast nie, welche Zeilen und Spalten es gibt; dann bleiben sie stehen.
    const [dieselbenKlassen, dieselbenFaecher] = [gleichbleibend<Class>(), gleichbleibend<Subject>()];
    const filteredClasses = $derived(dieselbenKlassen(gezeigt.klassen));
    const spalten = $derived(kursspalten(filteredClasses, matrixState.stundenIn));
    const filteredSubjects = $derived.by(() => {
        // Zuerst die Klassenleitung, dann die übrigen Sonderaufgaben, dann nach Namen.
        const rang = (f: Subject) => Number(f.id !== "KL") + Number(!f.is_special_role);
        return dieselbenFaecher([...gezeigt.faecher].sort((a, b) => rang(a) - rang(b) || a.name.localeCompare(b.name, "de")));
    });

    // Was in den sichtbaren Klassen und Fächern noch zu verteilen ist.
    const zellen = $derived(stundenzellen(filteredClasses, filteredSubjects, matrixState.stundenIn, (k, f) => matrixState.zuteilungenIn(k, f).length > 0));
    const jeFach = $derived(summen(zellen, (z) => z.fach.id));
    const jeSpalte = $derived(summen(zellen, (z) => spalten.spalteVon(z.klasse).id));
    const gesamt = $derived(summen(zellen, () => "gesamt").gesamt);

    return {
        get klassenfilter() { return klassenfilter; },
        get filterFach() { return filterFach; },
        set filterFach(val) { filterFach = val; },

        get filteredClasses() { return filteredClasses; },
        get spalten() { return spalten; },
        get filteredSubjects() { return filteredSubjects; },
        get jeFach() { return jeFach; },
        get jeSpalte() { return jeSpalte; },
        get gesamt() { return gesamt; }
    };
}
