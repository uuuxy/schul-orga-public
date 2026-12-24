// setup.ts – Läuft vor jeder Testdatei.

import '@testing-library/jest-dom/vitest';

// jsdom kennt <dialog> nur als Element, ohne showModal() und close() (Stand jsdom 31).
// ModalWrapper braucht beides; hier genügt es, das open-Attribut zu setzen.
if (!HTMLDialogElement.prototype.showModal) {
    HTMLDialogElement.prototype.showModal = function (this: HTMLDialogElement) {
        this.open = true;
    };
    HTMLDialogElement.prototype.close = function (this: HTMLDialogElement) {
        this.open = false;
        this.dispatchEvent(new Event('close'));
    };
}

// Was sonst SvelteKit liefert ($app/…), gibt es in den Tests als Attrappe.
import { vi } from 'vitest';

vi.mock('$app/env', () => ({
    browser: true,
    dev: true,
    building: false
}));

vi.mock('$app/navigation', () => ({
    goto: vi.fn(),
    invalidate: vi.fn(),
    refreshAll: vi.fn(),
    preloadCode: vi.fn(),
    preloadData: vi.fn()
}));

vi.mock('$app/state', () => ({
    page: {
        url: new URL('http://localhost'),
        params: {},
        route: { id: '/' },
        status: 200,
        error: null,
        data: {},
        state: {},
        form: null
    },
    navigating: {
        from: null,
        to: null,
        type: null,
        willUnload: null,
        delta: null,
        complete: null
    },
    updated: {
        current: false,
        check: async () => false
    }
}));

// jsdom misst keine Größen.
globalThis.ResizeObserver = vi.fn().mockImplementation(() => ({
    observe: vi.fn(),
    unobserve: vi.fn(),
    disconnect: vi.fn()
}));
