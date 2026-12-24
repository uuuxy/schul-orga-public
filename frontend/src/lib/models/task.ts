/**
 * task.ts – Haupttyp-Export für das Task-Modell.
 */
// Zentrale Exporte für Task-Modelle.

export type { CreateTaskPayload } from './task.core';

export type {
    AntragFormular,
    AntragFuerBeteiligte,
    AntragOhneInternes,
    Attachment,
    Beteiligung,
    Category,
    Department,
    Ereignis,
    EreignisArt,
    Recht,
    Task,
    TaskApproval,
} from './api.gen';

export { TaskStatus } from '#lib/types/domain.ts';
export { STATUS_LABELS } from './task.core';

export type {
    WanderzettelDetails,
    EventDetails,
    WeihnachtsfeierDetails,
    RaumAenderungDetails,
    PlanungMitteilungDetails,
    UnterrichtsbesuchDetails,
    UnterrichtsbesuchParticipant,
    UnterrichtsbesuchType,
    UnterrichtsbesuchVisitMode,
    PlanungMitteilungType,
    KonferenzType
} from './task.details';

export {
    EMPTY_WANDERZETTEL,
    EMPTY_EVENT_DETAILS,
    EMPTY_WEIHNACHTSFEIER,
    EMPTY_RAUM_AENDERUNG,
    EMPTY_PLANUNG_MITTEILUNG,
    EMPTY_UNTERRICHTSBESUCH
} from './task.details';
