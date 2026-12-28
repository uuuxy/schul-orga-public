// store.go – Store-Initialisierung und DataStore-Interface.
//
// Definiert das zentrale Interface für alle Datenbankzugriffe
// und initialisiert die PostgreSQL-Verbindung mit Migrationen.
package store

import (
	"context"
	"time"

	"schul-orga/backend/internal/domain"
)

// Repository definiert das Interface für den Datenzugriff (Postgres).
// TaskReader liest Aufgabendaten
type TaskReader interface {
	GetTasksByIDs(ctx context.Context, ids []int) ([]domain.Task, error)
	GetTaskByID(context.Context, int) (*domain.Task, error)
	GetTaskByTrackingToken(ctx context.Context, token string) (*domain.Task, error)
	GetTasksByRequestor(ctx context.Context, email string, limit int) ([]domain.Task, error)
	Schultermine(ctx context.Context, von, bis string) ([]domain.Schultermin, error)
	Termine(ctx context.Context, von, bis string) ([]domain.Schultermin, error)
	GetTaskCounts(ctx context.Context) (map[string]int, error)
	GetTasksPaginated(ctx context.Context, filter domain.TaskFilter, page, limit int) (*domain.PaginatedTasks, error)
	FindSimilarTasks(ctx context.Context, task domain.Task) ([]domain.Task, error)
	GetTaskApprovals(ctx context.Context, taskID int) ([]domain.TaskApproval, error)
	GetApprovalByToken(ctx context.Context, token string) (*domain.TaskApproval, error)
}

// TaskWriter modifiziert Aufgabendaten
type TaskWriter interface {
	CreateTaskWithAttachments(ctx context.Context, task domain.Task, attachmentIDs []int, beteiligte []domain.TaskApproval) (int, error)
	UpdateTask(ctx context.Context, task domain.Task, anhaenge []int, stellen domain.Stellenwechsel, aenderung domain.Ereignis) error
	UpdateTaskStatus(ctx context.Context, id int, bisher, status domain.TaskStatus, reason, wer string) error
	UpdateTasksStatus(ctx context.Context, bisher map[int]domain.TaskStatus, status domain.TaskStatus, reason, wer string) (geaendert, anders []int, err error)
	UpdateTaskNotes(ctx context.Context, id int, vorher, notes string) error
	KommentarSchreiben(ctx context.Context, taskID int, stelle, text, wer string) error
	CreateAttachment(ctx context.Context, attachment domain.Attachment) (int, error)
	WartendeAnhaenge(ctx context.Context, adresse string) (int, error)
	ArchiveTask(ctx context.Context, id int) (bool, error)
	ArchiveTasks(ctx context.Context, ids []int) ([]int, error)
	UnarchiveTask(ctx context.Context, id int) error
}

// Approver verwaltet die Beteiligung der Stellen (beteiligung.go)
type Approver interface {
	CreateTaskApproval(ctx context.Context, approval domain.TaskApproval, wer string) error
	AntwortZurBeteiligung(ctx context.Context, beteiligungID int, status domain.TaskStatus, comment, wer string) error

	// Meldungen folgen dem Protokoll (meldungen.go)
	OffeneMeldungen(ctx context.Context, limit int) ([]domain.Protokolleintrag, error)
	Gemeldet(ctx context.Context, nr int64) error
	AnfrageLinkSetzen(ctx context.Context, beteiligungID int, token string) error
	StatusLinkSetzen(ctx context.Context, taskID int, token string) error
	MeineFreigaben(ctx context.Context, email string, limit int) ([]domain.Freigabe, error)
	DeleteTaskApproval(ctx context.Context, taskID int, role, wer string) error
}

// SessionManager verwaltet Benutzersitzungen
type SessionManager interface {
	SaveSession(ctx context.Context, token, csrfToken, adresse string, ablauf time.Time) error
	GetSession(ctx context.Context, token string) (domain.Sitzung, error)
	ExtendSession(ctx context.Context, token string, ablauf time.Time) error
	DeleteSession(ctx context.Context, token string) error
	CleanupSessions(ctx context.Context) error
	// Role & Department Management (Rollen & Abteilungen)
	GetAllRoles(ctx context.Context) (map[string]string, error)
	UpdateUserRole(ctx context.Context, email string, role string) error
	SyncAdmins(ctx context.Context, adminEmails []string) error
}

// CategoryManager verwaltet Kategorien
type CategoryManager interface {
	CreateCategory(context.Context, domain.Category) error
	GetCategories(context.Context) ([]domain.Category, error)
	UpdateCategory(context.Context, domain.Category) error
	DeleteCategory(ctx context.Context, id int) error
	StellenFuerKategorie(ctx context.Context, kategorie string) ([]domain.Department, error)
}

// LegacyRepo verwaltet Wartungs- und sonstige Methoden
type LegacyRepo interface {
	GetDepartments(ctx context.Context) ([]domain.Department, error)
	GetDepartmentByID(ctx context.Context, id string) (*domain.Department, error)
	UpdateDepartment(ctx context.Context, dept domain.Department, wer string) error
	DeleteDepartment(ctx context.Context, id string) error

	Ping() error
	Mailstau(ctx context.Context) (domain.Mailstau, error)
	PopulateTaskDetails(ctx context.Context, tasks []domain.Task) error
}

// Repository definiert das Interface für den Datenzugriff (Postgres).
// Es komponiert nun die kleineren Interfaces (ISP).
type Repository interface {
	TaskReader
	TaskWriter
	Approver
	SessionManager
	CategoryManager
	LegacyRepo
	KollegiumRepo
	WunschmatrixRepo
	PlanungsjahrRepo
}

// KollegiumRepo verwaltet die Lehrkräfte: Adresse, Kürzel und Fächer.
type KollegiumRepo interface {
	GetLehrkraefte(ctx context.Context) ([]domain.Lehrkraft, error)
	GetLehrkraft(ctx context.Context, email string) (domain.Lehrkraft, error)
	GetLehrkraftNachKuerzel(ctx context.Context, kuerzel string) (domain.Lehrkraft, error)
	HatZugang(ctx context.Context, email string) (bool, error)
	SaveLehrkraft(ctx context.Context, l domain.Lehrkraft) error
	DeleteLehrkraft(ctx context.Context, id int) error
	LehrkraefteAbgleichen(ctx context.Context, liste []domain.Lehrkraft) (domain.Kollegiumsabgleich, error)
	LoescheEntfernte(ctx context.Context, monate int) (int64, error)
	GetMeineFaecher(ctx context.Context, lehrkraft int) ([]domain.Subject, error)
	SetzeMeineFaecher(ctx context.Context, lehrkraft int, faecher []string) error
	FaecherImportieren(ctx context.Context, liste []domain.Fachzuordnung) (neu []string, err error)
}

// WunschmatrixRepo verwaltet die Unterrichtswuensche
type WunschmatrixRepo interface {
	GetMatrixData(ctx context.Context, schoolYear string) (*domain.MatrixData, error)
	GetWishes(ctx context.Context, schoolYear string) ([]domain.Wish, error)
	SaveWish(ctx context.Context, wunsch domain.Wish) (domain.Wish, error)
	DeleteWish(ctx context.Context, id, lehrkraft int, schoolYear string) error
	GetAllSubjects(ctx context.Context) ([]domain.Subject, error)
	VorschlagUebernehmen(ctx context.Context, schoolYear string, zuteilungen []domain.Zuteilung) error
	GetZuteilungen(ctx context.Context, schoolYear string) ([]domain.Zuteilung, error)
	SaveZuteilung(ctx context.Context, z domain.Zuteilung) (domain.Zuteilung, error)
	DeleteZuteilung(ctx context.Context, id int) (domain.Zuteilung, error)
	GetPlanungslehrkraefte(ctx context.Context, schoolYear string) ([]domain.Planungslehrkraft, error)
	GetMeineEinsatzwuensche(ctx context.Context, lehrkraft int, schoolYear string) (domain.Einsatzwuensche, error)
	SaveMeineStunden(ctx context.Context, lehrkraft int, schoolYear string, st domain.LehrkraftStunden) error
	SaveMeinSonstiges(ctx context.Context, lehrkraft int, schoolYear string, so domain.Sonstiges) error
	MarkiereAbgegeben(ctx context.Context, lehrkraft int, schoolYear string) (time.Time, error)
	LoescheAltePlanung(ctx context.Context, vor string) (int64, error)
}

// PlanungsjahrRepo verwaltet, was zu einem Schuljahr der Planung gehört: Klassen, Kurse, Abfrage
// und Veröffentlichung (Planungsseite).
type PlanungsjahrRepo interface {
	GetKlassen(ctx context.Context, schoolYear string) ([]domain.Class, error)
	GetKlassengruppen(ctx context.Context, schoolYear string) ([]domain.Klassengruppe, error)
	SetzeKlassenzahl(ctx context.Context, schoolYear string, k domain.Klassenzahl, trotzdem bool) error
	UebernimmKlassenvorlage(ctx context.Context, schoolYear string) error
	GetKursjahrgaenge(ctx context.Context, schoolYear string) ([]domain.Kursjahrgang, error)
	SetzeKurse(ctx context.Context, schoolYear string, j domain.Kursjahrgang, trotzdem bool) error
	SchreibeKlassenFort(ctx context.Context, von, nach string, mitZuteilungen bool) (domain.Fortschreibung, error)
	StarteAbfrage(ctx context.Context, schoolYear string, frist time.Time) error
	OeffneAbfrage(ctx context.Context, schoolYear string, frist time.Time) error
	BeendeAbfrage(ctx context.Context, schoolYear string) error
	GetAbfrage(ctx context.Context, schoolYear string) (domain.Abfrage, error)
	GetPlanungsjahr(ctx context.Context, laufendes string) (string, error)
	Veroeffentliche(ctx context.Context, schoolYear string) error
	NimmZurueck(ctx context.Context, schoolYear string) error
	VeroeffentlichtAm(ctx context.Context, schoolYear string) (*time.Time, error)
	GetVeroeffentlichtesJahr(ctx context.Context) (string, error)
}
