// params.go – Wie groß eine Anfrage sein darf.
package common

// MaxRequestBodySize: höchstens 1 MB JSON je Anfrage, überall gleich. Anhänge haben eine eigene Grenze.
const MaxRequestBodySize = 1024 * 1024
