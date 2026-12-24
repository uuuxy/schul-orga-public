package store

import (
	"context"
	"maps"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Die Admins aus ADMIN_EMAILS werden Admins, jede Adresse klein geschrieben und einmal; andere
// Rollen bleiben, wie die Schulleitung sie vergeben hat.
func TestSyncAdmins(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	pruefe(t, s.UpdateUserRole(ctx, " Lehrkraft@example.com ", domain.RoleStaff))
	pruefe(t, s.SyncAdmins(ctx, []string{"admin1@example.com", " ADMIN1@example.com ", ""}))
	pruefe(t, s.SyncAdmins(ctx, nil))
	rollen, err := s.GetAllRoles(ctx)
	pruefe(t, err)
	if !maps.Equal(rollen, map[string]string{"admin1@example.com": domain.RoleAdmin, "lehrkraft@example.com": domain.RoleStaff}) {
		t.Errorf("Rollen: %v", rollen)
	}
}

// Anmelden darf sich, wer im Kollegium steht, für eine Stelle antwortet oder sie vertritt, oder Anträge
// bearbeitet. Ein Postfach der Schule allein genügt nicht, auch nicht mit der Rolle „Lehrkraft“.
func TestHatZugang(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	lehrkraft(t, s, "weber@schule.test", "WEB")
	weg := lehrkraft(t, s, "weg@schule.test", "WEG")
	pruefe(t, s.DeleteLehrkraft(ctx, weg))
	pruefe(t, s.UpdateDepartment(ctx, domain.Department{ID: "role_technik", Name: "Technik", ManagerEmail: "Technik@schule.test", Vertretung: "vertretung@schule.test"}, "admin@schule.test"))
	for adresse, rolle := range map[string]string{"buero@schule.test": domain.RoleStaff, "chef@schule.test": domain.RoleAdmin, "frueher@schule.test": domain.RoleTeacher} {
		pruefe(t, s.UpdateUserRole(ctx, adresse, rolle))
	}
	for adresse, soll := range map[string]bool{
		"weber@schule.test": true, "WEBER@schule.test": true, "technik@schule.test": true, "vertretung@schule.test": true,
		"buero@schule.test": true, "chef@schule.test": true,
		"weg@schule.test": false, "frueher@schule.test": false, "lena.schmidt@schule.test": false, "": false,
	} {
		if ja, err := s.HatZugang(ctx, adresse); err != nil || ja != soll {
			t.Errorf("%q: %v %v, erwartet %v", adresse, ja, err, soll)
		}
	}
}
