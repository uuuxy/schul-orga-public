/**
 * toastState.svelte.ts – die Meldung, die die Snackbar zeigt.
 *
 * addToast(text, art, dauer) zeigt eine kurze Meldung unten an. Wie Material 3 es vorgibt und
 * die Google-Apps es machen, steht immer nur eine da: Eine neue ersetzt die alte. Die Art
 * bestimmt nicht die Farbe, nur wie dringend ein Screenreader vorliest (siehe Snackbar.svelte).
 */
export type Toast = {
    id: string;
    message: string;
    type: "error" | "success" | "info" | "warning";
};

/** M3: vier bis zehn Sekunden. Ein langer Satz steht länger da, damit man ihn zu Ende lesen kann. */
const lesezeit = (text: string): number => Math.min(10_000, Math.max(5000, 70 * text.length));

function createToastState() {
    let aktuell: Toast | null = $state(null);
    let timer: ReturnType<typeof setTimeout> | undefined;

    function addToast(message: string, type: Toast["type"] = "error", duration = lesezeit(message)) {
        clearTimeout(timer);
        const id = crypto.randomUUID();
        aktuell = { id, message, type };
        timer = setTimeout(() => removeToast(id), duration);
    }

    function removeToast(id: string) {
        if (aktuell?.id === id) aktuell = null;
    }

    return {
        get aktuell() { return aktuell; },
        addToast,
        removeToast
    };
}

export const toastState = createToastState();
