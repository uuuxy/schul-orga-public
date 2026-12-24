/**
 * deviceState – Automatische Geräte-Erkennung (Smartboard / Ultra-Wide)
 * Nutzt matchMedia und window.innerWidth um isTouch und isUltraWide zu definieren.
 */
import { toastState } from "./toastState.svelte";

function createDeviceState() {
    let isTouch = $state(false);
    let isUltraWide = $state(false);
    let initialized = $state(false);

    function init() {
        if (initialized) return;
        if (typeof window === "undefined") return;
        initialized = true;

        // Touch-Erkennung via matchMedia('(pointer: coarse)')
        const touchQuery = window.matchMedia("(pointer: coarse)");
        isTouch = touchQuery.matches;
        touchQuery.addEventListener("change", (e) => {
            isTouch = e.matches;
            if (e.matches) {
                toastState.addToast("Smartboard-Modus aktiviert", "info");
            }
        });

        // Ultra-Wide-Erkennung (> 2400px)
        const checkUltraWide = () => {
            isUltraWide = window.innerWidth > 2400;
        };
        checkUltraWide();
        window.addEventListener("resize", checkUltraWide);
    }

    return {
        get isTouch() { return isTouch; },
        get isUltraWide() { return isUltraWide; },
        init
    };
}

export const deviceState = createDeviceState();
