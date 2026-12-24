/**
 * wishMatrixLogic.svelte.ts – welche Klassen und Fächer die Matrix zeigt und was darin noch offen ist.
 */
import type { Subject, Wish } from "#lib/models/api.gen.ts";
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

    const gezeigt = $derived(mitStunden(klassenfilter.klassen, matrixState.subjects.filter(passtZurAuswahl), matrixState.stundenIn, [...matrixState.wuensche, ...matrixState.gezeigteZuteilungen]));
    const filteredClasses = $derived(gezeigt.klassen);
    const spalten = $derived(kursspalten(filteredClasses, matrixState.stundenIn));
    const filteredSubjects = $derived.by(() => {
        // Zuerst die Klassenleitung, dann die übrigen Sonderaufgaben, dann nach Namen.
        const rang = (f: Subject) => Number(f.id !== "KL") + Number(!f.is_special_role);
        return [...gezeigt.faecher].sort((a, b) => rang(a) - rang(b) || a.name.localeCompare(b.name, "de"));
    });

    // Was in den sichtbaren Klassen und Fächern noch zu verteilen ist.
    const zellen = $derived(stundenzellen(filteredClasses, filteredSubjects, matrixState.stundenIn, (k, f) => matrixState.zuteilungenIn(k, f).length > 0));
    const jeFach = $derived(summen(zellen, (z) => z.fach.id));
    const jeSpalte = $derived(summen(zellen, (z) => spalten.spalteVon(z.klasse).id));
    const gesamt = $derived(summen(zellen, () => "gesamt").gesamt);

    const matrix = $derived.by(() => {
        const m = filteredClasses.reduce((acc, c) => {
            acc[c.id] = filteredSubjects.reduce((sAcc, s) => {
                sAcc[s.id] = [];
                return sAcc;
            }, {} as Record<string, Wish[]>);
            return acc;
        }, {} as Record<number, Record<string, Wish[]>>);

        for (const w of matrixState.wuensche) {
            const classObj = m[w.class_id];
            if (classObj) {
                const subjectArr = classObj[w.subject_id];
                if (subjectArr) {
                    subjectArr.push(w);
                }
            }
        }
        return m;
    });

    return {
        get klassenfilter() { return klassenfilter; },
        get filterFach() { return filterFach; },
        set filterFach(val) { filterFach = val; },

        get filteredClasses() { return filteredClasses; },
        get spalten() { return spalten; },
        get filteredSubjects() { return filteredSubjects; },
        get jeFach() { return jeFach; },
        get jeSpalte() { return jeSpalte; },
        get gesamt() { return gesamt; },
        get matrix() { return matrix; }
    };
}
