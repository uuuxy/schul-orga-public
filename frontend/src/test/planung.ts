/** planung.ts – Beispieldaten für die Tests der Planung. */
import type { Class, LehrkraftMitAngaben, Subject, Wish, Zuteilung } from "#lib/models/api.gen.ts";

let naechste = 1;

export const klasse = (id: number, name: string, grade_level: number, school_type = "G"): Class => ({ id, name, grade_level, school_type });
export const fach = (id: string, name = id): Subject => ({ id, name, is_special_role: false });
export const wunsch = (user_kuerzel: string, priority: number, class_id = 1, subject_id = "M"): Wish => ({
    id: naechste++, user_id: 1, user_kuerzel, class_id, subject_id, priority, school_year: "26/27",
});
export const zuteilung = (user_kuerzel: string, class_id = 1, subject_id = "M", herkunft = "hand"): Zuteilung => ({
    id: naechste++, school_year: "26/27", class_id, subject_id, user_id: 1, user_kuerzel, herkunft, created_at: "",
});
export const lehrkraft = (kuerzel: string, mehr: Partial<LehrkraftMitAngaben> = {}): LehrkraftMitAngaben => ({
    id: naechste++, email: `${kuerzel.toLowerCase()}@schule.test`, kuerzel, vorname: "", nachname: "", faecher: [],
    deputat: null, reduzierung: 0, grund: "", klassenleitung: "", ags: "", aufsichten: "", stundenplan: "", hinweis: "", abgegeben_am: null,
    ...mehr,
});
