package store

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// Eine Sitzung gilt bis zu ihrem Ende, die Rolle, wie sie in diesem Augenblick vergeben ist.
func TestSitzung(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	pruefe(t, s.SaveSession(ctx, "token", "csrf", "sl@schule.test", time.Now().Add(time.Hour)))

	for _, rolle := range []string{domain.RoleTeacher, domain.RoleAdmin} {
		if rolle != domain.RoleTeacher {
			pruefe(t, s.UpdateUserRole(ctx, "sl@schule.test", rolle))
		}
		sitzung, err := s.GetSession(ctx, "token")
		pruefe(t, err)
		if sitzung.Adresse != "sl@schule.test" || sitzung.Rolle != rolle || sitzung.CSRFHash != util.HashToken("csrf") {
			t.Errorf("Sitzung: %+v, erwartet Rolle %s", sitzung, rolle)
		}
	}

	spaeter := time.Now().Add(24 * time.Hour)
	pruefe(t, s.ExtendSession(ctx, "token", spaeter))
	if sitzung, _ := s.GetSession(ctx, "token"); sitzung.Ablauf.Sub(spaeter).Abs() > time.Second {
		t.Errorf("Ablauf %v, erwartet %v", sitzung.Ablauf, spaeter)
	}

	pruefe(t, s.ExtendSession(ctx, "token", time.Now().Add(-time.Second)))
	for _, token := range []string{"token", "unbekannt"} {
		if _, err := s.GetSession(ctx, token); !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("%s: %v, erwartet ErrNoRows", token, err)
		}
	}
	pruefe(t, s.CleanupSessions(ctx))
	var anzahl int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&anzahl); err != nil || anzahl != 0 {
		t.Errorf("%d abgelaufene Sitzungen übrig (%v)", anzahl, err)
	}
}
