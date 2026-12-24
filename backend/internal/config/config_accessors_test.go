package config

import (
	"net/url"
	"testing"
)

// Die Datenbank bekommt Name und Passwort so, wie sie eingetragen sind, auch mit Leerzeichen und
// den Zeichen, die in einer Adresse etwas bedeuten.
func TestGetDSN(t *testing.T) {
	c := &Config{}
	c.DB.User, c.DB.Password = "planer user", "a b+c@d/e:f?g#h%i§"
	c.DB.Host, c.DB.Port, c.DB.Name, c.DB.SSLMode = "db", "5432", "schulplaner_db", "disable"

	adresse, err := url.Parse(c.GetDSN())
	if err != nil {
		t.Fatal(err)
	}
	passwort, _ := adresse.User.Password()
	if adresse.User.Username() != c.DB.User || passwort != c.DB.Password {
		t.Errorf("angekommen: %q %q", adresse.User.Username(), passwort)
	}
	if adresse.Host != "db:5432" || adresse.Path != "/schulplaner_db" || adresse.Query().Get("sslmode") != "disable" || adresse.Query().Get("timezone") != "Europe/Berlin" {
		t.Errorf("Adresse: %s", adresse.Redacted())
	}
}
