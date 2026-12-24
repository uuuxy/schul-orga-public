/**
 * themeState.svelte.ts – helles oder dunkles Design, gewählt im Konto-Menü; ohne Wahl wie das Gerät.
 * Die Wahl steht im Cookie „theme“, static/theme.js wendet sie schon vor dem ersten Bild an.
 */
const THEMES = ['light', 'dark', 'system'] as const;
export type Theme = (typeof THEMES)[number];

const EIN_JAHR = 31_536_000;
const geraetIstDunkel = () => window.matchMedia('(prefers-color-scheme: dark)');

export class ThemeState {
    mode = $state<Theme>('system');

    /** Einmal beim Start: die gespeicherte Wahl, und solange es keine gibt, dem Gerät folgen. */
    init(): void {
        const gespeichert = /(?:^|; )theme=([^;]+)/.exec(document.cookie)?.[1];
        this.mode = THEMES.find((t) => t === gespeichert) ?? 'system';
        this.#anwenden();
        geraetIstDunkel().addEventListener('change', () => this.#anwenden());
    }

    setMode(mode: Theme): void {
        this.mode = mode;
        document.cookie = `theme=${mode}; path=/; max-age=${EIN_JAHR}; SameSite=Lax`;
        this.#anwenden();
    }

    #anwenden(): void {
        const dunkel = this.mode === 'dark' || (this.mode === 'system' && geraetIstDunkel().matches);
        document.documentElement.classList.toggle('dark', dunkel);
        if (this.mode === 'system') document.documentElement.removeAttribute('data-theme');
        else document.documentElement.setAttribute('data-theme', this.mode);
        // Die Leiste des Browsers am Handy nimmt die Farbe der Kopfzeile an.
        const kopfzeile = getComputedStyle(document.documentElement).getPropertyValue('--color-surface').trim();
        document.querySelectorAll('meta[name="theme-color"]').forEach((m) => m.setAttribute('content', kopfzeile));
    }
}

export const themeState = new ThemeState();
