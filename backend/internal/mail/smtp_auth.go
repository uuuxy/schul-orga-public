// smtp_auth.go – SMTP-Authentifizierung.
//
// Implementiert LOGIN-Auth für SMTP-Server, die nur LOGIN unterstützen.
package mail

import (
	"encoding/base64"
	"fmt"
	"net/smtp"
	"strings"
)

// loginAuth implementiert den LOGIN-Auth-Mechanismus für SMTP.
type loginAuth struct {
	username, password string
}

// LoginAuth erzeugt eine SMTP-Auth-Instanz für LOGIN.
func LoginAuth(username, password string) smtp.Auth {
	return &loginAuth{username, password}
}

func (a *loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if more {
		switch strings.ToLower(string(fromServer)) {
		case "username:":
			return []byte(a.username), nil
		case "password:":
			return []byte(a.password), nil
		default:
			// Einige Server senden Base64-kodierte Prompts
			decoded, _ := base64.StdEncoding.DecodeString(string(fromServer))
			switch strings.ToLower(string(decoded)) {
			case "username:":
				return []byte(a.username), nil
			case "password:":
				return []byte(a.password), nil
			}
			return nil, fmt.Errorf("unexpected server challenge: %s", fromServer)
		}
	}
	return nil, nil
}
