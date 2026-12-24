// Helles oder dunkles Design schon vor dem ersten Bild, sonst blitzt die Seite hell auf. Danach
// übernimmt src/lib/state/themeState.svelte.ts, dort stehen auch die Regeln.
(function () {
    const wahl = /(?:^|; )theme=(light|dark)/.exec(document.cookie)?.[1];
    const dunkel = wahl ? wahl === 'dark' : window.matchMedia('(prefers-color-scheme: dark)').matches;
    document.documentElement.classList.toggle('dark', dunkel);
    if (wahl) document.documentElement.setAttribute('data-theme', wahl);
})();
