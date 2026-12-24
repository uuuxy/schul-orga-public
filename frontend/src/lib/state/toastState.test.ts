import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { toastState } from './toastState.svelte';

// Material 3 und die Google-Apps zeigen immer nur eine Snackbar: Eine neue ersetzt die alte.
describe('toastState: eine Meldung zur Zeit', () => {
    beforeEach(() => vi.useFakeTimers());
    afterEach(() => {
        if (toastState.aktuell) toastState.removeToast(toastState.aktuell.id);
        vi.useRealTimers();
    });

    it('ersetzt die alte Meldung durch die neue', () => {
        toastState.addToast('Gespeichert', 'success');
        toastState.addToast('Speichern fehlgeschlagen', 'error');

        expect(toastState.aktuell).toMatchObject({ message: 'Speichern fehlgeschlagen', type: 'error' });
    });

    it('verschwindet nach ihrer Dauer, und die Uhr der alten Meldung beendet die neue nicht', () => {
        toastState.addToast('eins', 'info', 1000);
        vi.advanceTimersByTime(800);
        toastState.addToast('zwei', 'info', 1000);

        vi.advanceTimersByTime(300); // Hier wäre die Uhr von „eins“ abgelaufen.
        expect(toastState.aktuell?.message).toBe('zwei');

        vi.advanceTimersByTime(800);
        expect(toastState.aktuell).toBeNull();
    });

    it('schließt nur die gemeinte Meldung', () => {
        toastState.addToast('alt', 'info');
        const alteId = toastState.aktuell!.id;
        toastState.addToast('neu', 'info');

        toastState.removeToast(alteId);
        expect(toastState.aktuell?.message).toBe('neu');

        toastState.removeToast(toastState.aktuell!.id);
        expect(toastState.aktuell).toBeNull();
    });
});
