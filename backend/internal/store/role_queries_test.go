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
