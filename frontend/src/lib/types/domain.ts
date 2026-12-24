/** domain.ts – der Stand eines Antrags, wie der Server ihn nennt. */
import type { TaskStatus as Stand } from "#lib/models/api.gen.ts";

export const TaskStatus = {
    Open: "Open",
    Approved: "Approved",
    Rejected: "Rejected",
    PendingApproval: "PendingApproval",
    Notified: "Notified",
    /** Von der Lehrkraft zurückgezogen, bevor entschieden wurde (liegt im Archiv). */
    Withdrawn: "Withdrawn",
} as const satisfies Record<Stand, Stand>;

export type TaskStatus = Stand;

/** Noch nicht entschieden: Der Antrag liegt bei den Stellen oder bei der Schulleitung. */
export const istOffen = ({ status }: { status: TaskStatus }): boolean =>
    status === TaskStatus.Open || status === TaskStatus.PendingApproval;
