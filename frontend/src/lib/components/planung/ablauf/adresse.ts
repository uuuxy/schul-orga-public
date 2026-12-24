/** adresse.ts – Adressen der Planungsseite; Ansicht und Schuljahr stehen darin (Zurück, Neuladen). */
export type Planungsansicht = "cockpit" | "klassen";

export function planungsAdresse(jahr: string, ansicht?: Planungsansicht): string {
    return `/dashboard/planung?${ansicht ? `ansicht=${ansicht}&` : ""}jahr=${jahr}`;
}
