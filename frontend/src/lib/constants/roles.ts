/**
 * Die Benutzerrollen, wie backend/internal/domain/roles.go. Die Stellen (Hausmeister, Technik …)
 * sind keine Benutzerrollen; sie stehen mit Person und Vertretung bei den Abteilungen.
 */
export const ROLES = {
    ADMIN: 'admin',
    TEACHER: 'teacher',
    STAFF: 'staff',
} as const;

/** Schulleitung und Vertretungsteam: Sie sehen alle Anträge und den Kalender. */
export const istSchulleitung = (rolle: string | undefined): boolean => rolle === ROLES.ADMIN || rolle === ROLES.STAFF;

/** Planung und Einstellungen gehören Administratoren. */
export const istAdmin = (rolle: string | undefined): boolean => rolle === ROLES.ADMIN;
