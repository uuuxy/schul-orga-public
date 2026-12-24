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
		env, ohneAnmeldung, domain, admins string
		startet                            bool
	}{
		{"development", "true", "", "", true},
		{"development", "", "", "chef@schule.test", false}, // ohne MAIL_DOMAIN kann sich niemand anmelden
		{"development", "", "schule.test", "chef@schule.test", true},
		{"production", "", "schule.test", "chef@schule.test", true},
		{"production", "", "schule.test", " , ", false}, // eingetragen ist noch niemand, also käme niemand hinein
		{"production", "true", "schule.test", "chef@schule.test", false},
		{"prod", "true", "schule.test", "chef@schule.test", false},
	} {
		t.Setenv("ENV", f.env)
		t.Setenv("DISABLE_AUTH", f.ohneAnmeldung)
		t.Setenv("MAIL_DOMAIN", f.domain)
		t.Setenv("ADMIN_EMAILS", f.admins)
		cfg, err := LoadConfig()
		if err == nil {
			err = cfg.Validate()
		}
		if (err == nil) != f.startet {
			t.Errorf("%+v: %v", f, err)
		}
	}
}
