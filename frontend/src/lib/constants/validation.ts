/**
 * validation.ts – wie lang die Eingaben eines Antrags höchstens sein dürfen. Dieselben Grenzen prüft
 * der Server (backend/internal/api/task_validation.go).
 */
export const VALIDATION_LIMITS = {
    TITLE_MAX: 500,
    DESCRIPTION_MAX: 2000,
    CLASS_MAX: 100,
    DESTINATION_MAX: 200,
    COST_MAX: 20,
    PEDAGOGICAL_GOAL_MAX: 1000,
    NOTES_MAX: 1000,
} as const;
