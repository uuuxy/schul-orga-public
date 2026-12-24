package util

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

// Nach einem Programmfehler beginnt die Arbeit neu; endet sie von selbst oder der Server, ist Schluss.
func TestImHintergrund(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, serverEndet := context.WithCancel(t.Context())
		var stolpert, fertig, immer int
		ImHintergrund(ctx, "stolpert zweimal", func(ctx context.Context) {
			if stolpert++; stolpert < 3 {
				panic("kaputt")
			}
			<-ctx.Done()
		})
		ImHintergrund(ctx, "endet von selbst", func(context.Context) { fertig++ })
		ImHintergrund(ctx, "geht nie", func(context.Context) {
			immer++
			panic("kaputt")
		})
		time.Sleep(4*pauseNachAbbruch + time.Second)
		synctest.Wait()
		if stolpert != 3 || fertig != 1 || immer != 5 {
			t.Errorf("Läufe %d, %d, %d; erwartet 3, 1, 5", stolpert, fertig, immer)
		}
		serverEndet()
		time.Sleep(3 * pauseNachAbbruch)
		if immer != 5 {
			t.Errorf("nach dem Ende des Servers noch %d Läufe", immer-5)
		}
	})
}
