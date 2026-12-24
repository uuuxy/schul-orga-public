import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ThemeState } from './themeState.svelte';

const wurzel = document.documentElement;

describe('ThemeState', () => {
    let geraet: { matches: boolean; addEventListener: (art: string, tun: () => void) => void };
    let geraetWechselt: () => void;

    beforeEach(() => {
        document.cookie = 'theme=; path=/; max-age=0';
        wurzel.className = '';
        wurzel.removeAttribute('data-theme');
        geraet = { matches: false, addEventListener: (_, tun) => (geraetWechselt = tun) };
        vi.stubGlobal('matchMedia', () => geraet);
    });
    afterEach(() => vi.unstubAllGlobals());

    it('folgt ohne Wahl dem Gerät, auch wenn es zwischendurch wechselt', () => {
        const design = new ThemeState();
        design.init();
        expect([design.mode, wurzel.classList.contains('dark')]).toEqual(['system', false]);

        geraet.matches = true;
        geraetWechselt();
        expect(wurzel.classList.contains('dark')).toBe(true);
        expect(wurzel.hasAttribute('data-theme')).toBe(false);
    });

    it('merkt sich die Wahl im Cookie und bleibt dabei, egal was das Gerät zeigt', () => {
        const design = new ThemeState();
        design.init();
        design.setMode('dark');
        expect(document.cookie).toContain('theme=dark');
        expect([wurzel.classList.contains('dark'), wurzel.getAttribute('data-theme')]).toEqual([true, 'dark']);

        const nachNeuladen = new ThemeState();
        nachNeuladen.init();
        expect(nachNeuladen.mode).toBe('dark');
    });

    it('färbt die Leiste des Browsers wie die Kopfzeile', () => {
        document.head.innerHTML = '<meta name="theme-color" content="#4285f4">';
        wurzel.style.setProperty('--color-surface', ' #0e1513');
        new ThemeState().init();
        expect(document.querySelector('meta')?.content).toBe('#0e1513');
        wurzel.style.removeProperty('--color-surface');
    });

    it('kehrt mit „wie am Gerät“ zum Gerät zurück', () => {
        const design = new ThemeState();
        design.init();
        design.setMode('dark');
        design.setMode('system');
        expect([wurzel.classList.contains('dark'), wurzel.hasAttribute('data-theme')]).toEqual([false, false]);
    });

    it('nimmt einen unbekannten Wert im Cookie nicht', () => {
        document.cookie = 'theme=lila; path=/';
        const design = new ThemeState();
        design.init();
        expect(design.mode).toBe('system');
    });
});
