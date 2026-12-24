package config

import "testing"

// Gelesen und geprüft wie beim Start: In der Produktion führt kein Weg an der Anmeldung vorbei.
func TestStartNurMitAnmeldung(t *testing.T) {
	for name, wert := range map[string]string{
		"DB_USER": "u", "DB_PASSWORD": "p", "DB_NAME": "d",
		"SMTP_HOST": "h", "SMTP_PORT": "p", "SMTP_USER": "u", "SMTP_PASS": "p", "SMTP_FROM": "f",
		"IMAP_HOST": "imap.schule.test", "IMAP_PORT": "993",
	} {
		t.Setenv(name, wert)
	}
	for _, f := range []struct {
		env, ohneAnmeldung, domain string
		startet                    bool
	}{
		{"development", "true", "", true},
		{"development", "", "", false}, // ohne MAIL_DOMAIN kann sich niemand anmelden
		{"development", "", "schule.test", true},
		{"production", "", "schule.test", true},
		{"production", "true", "schule.test", false},
		{"prod", "true", "schule.test", false},
	} {
		t.Setenv("ENV", f.env)
		t.Setenv("DISABLE_AUTH", f.ohneAnmeldung)
		t.Setenv("MAIL_DOMAIN", f.domain)
		cfg, err := LoadConfig()
		if err == nil {
			err = cfg.Validate()
		}
		if (err == nil) != f.startet {
			t.Errorf("%+v: %v", f, err)
		}
	}
}
