// token_hash.go – Token-Hashing.
//
// Erzeugt und vergleicht SHA-256-Hashes für sichere Token-Speicherung.
package util

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashToken erzeugt einen stabilen SHA-256-Hash für Tokens (Sessions/CSRF).
// Dadurch werden Tokens nicht im Klartext in der Datenbank gespeichert.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
