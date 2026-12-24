// Pflichtfelder melden sich am Feld, alle auf einmal, statt mit der Sprechblase des Browsers
// (docs/ERLEDIGT.md, Schritt 9).
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { flushSync } from 'svelte';
import FloatingLabelInput from '#lib/components/common/FloatingLabelInput.svelte';
import KlassenFeld from '#lib/components/form/KlassenFeld.svelte';
import M3Checkbox from '#lib/components/ui/M3Checkbox.svelte';
import { formularPruefen, meldungFuer, wennVollstaendig } from './feldpruefung.svelte';

function feld(html: string): HTMLInputElement {
    document.body.innerHTML = html;
    return document.body.firstElementChild as HTMLInputElement;
}

describe('meldungFuer: die Meldung am Feld zur Prüfung des Browsers', () => {
    it('sagt bei leeren Pflichtfeldern „Bitte ausfüllen.“, bei Checkboxen „Bitte bestätigen.“', () => {
        expect(meldungFuer(feld('<input required>'))).toBe('Bitte ausfüllen.');
        expect(meldungFuer(feld('<textarea required></textarea>') as unknown as HTMLTextAreaElement)).toBe('Bitte ausfüllen.');
        expect(meldungFuer(feld('<input type="checkbox" required>'))).toBe('Bitte bestätigen.');
        expect(meldungFuer(feld('<input required value="7G">'))).toBe('');
    });

    it('nimmt die eigene Meldung des Feldes (Zweig) und die zum Muster (Kosten)', () => {
        const klasse = feld('<input value="7a">');
        klasse.setCustomValidity('Für Klasse 7 bitte den Zweig angeben.');
        expect(meldungFuer(klasse)).toBe('Für Klasse 7 bitte den Zweig angeben.');
        const kosten = feld('<input pattern="\\d+" value="zwölf">');
        expect(meldungFuer(kosten, 'Bitte einen Betrag wie 12,50 eingeben.')).toBe('Bitte einen Betrag wie 12,50 eingeben.');
    });

    it('sagt bei einer Adresse ohne @, was fehlt', () => {
        expect(meldungFuer(feld('<input type="email" value="mueller">'))).toBe('Bitte eine gültige E-Mail-Adresse eingeben.');
    });

    it('sagt bei einem halb getippten Datum nicht „Bitte ausfüllen.“', () => {
        const datum = { type: 'date', validationMessage: '', validity: { valid: false, badInput: true, valueMissing: true } };
        expect(meldungFuer(datum as unknown as HTMLInputElement)).toBe('Bitte ein vollständiges Datum eingeben.');
    });
});

describe('formularPruefen: beim Absenden alle Fehler auf einmal, der Blick zum ersten', () => {
    beforeEach(() => {
        HTMLElement.prototype.scrollIntoView = vi.fn();
    });

    it('meldet jedes ungültige Feld und setzt den Fokus ins erste', () => {
        document.body.innerHTML = `<form novalidate>
            <input id="titel" value="Projekttag" required>
            <input id="klasse" required>
            <input id="datum" type="date" required>
            <input id="bestaetigt" type="checkbox" required>
        </form>`;
        const gemeldet: string[] = [];
        document.addEventListener('invalid', (e) => gemeldet.push((e.target as HTMLElement).id), true);

        expect(formularPruefen(document.querySelector('form')!)).toBe(false);
        expect(gemeldet).toEqual(['klasse', 'datum', 'bestaetigt']);
        expect(document.activeElement?.id).toBe('klasse');
    });

    it('lässt ein vollständiges Formular durch', () => {
        document.body.innerHTML = '<form novalidate><input required value="7G"></form>';
        expect(formularPruefen(document.querySelector('form')!)).toBe(true);
    });

    it('wennVollstaendig: sendet ein Formular der Einstellungen erst, wenn alles stimmt', () => {
        document.body.innerHTML = '<form novalidate><input id="kuerzel" required></form>';
        const formular = document.querySelector('form')!;
        const senden = vi.fn();
        formular.addEventListener('submit', wennVollstaendig(senden));

        formular.requestSubmit();
        expect(senden).not.toHaveBeenCalled();
        expect(document.activeElement?.id).toBe('kuerzel');

        document.querySelector('input')!.value = 'MUE';
        formular.requestSubmit();
        expect(senden).toHaveBeenCalledOnce();
    });
});

describe('Felder zeigen die Meldung selbst, bis sie stimmen', () => {
    it('Textfeld: Meldung beim Absenden, für Screenreader am Feld; weg, sobald ausgefüllt', async () => {
        render(FloatingLabelInput, { props: { id: 'title', label: 'Titel', required: true } });
        const eingabe = screen.getByLabelText('Titel *');
        expect(screen.queryByText('Bitte ausfüllen.')).toBeNull();

        (eingabe as HTMLInputElement).checkValidity();
        flushSync();
        expect(screen.getByText('Bitte ausfüllen.')).toBeInTheDocument();
        expect(eingabe).toHaveAttribute('aria-invalid', 'true');
        expect(eingabe).toHaveAccessibleDescription('Bitte ausfüllen.');

        await fireEvent.input(eingabe, { target: { value: 'Projekttag' } });
        await waitFor(() => expect(screen.queryByText('Bitte ausfüllen.')).toBeNull());
        expect(eingabe).toHaveAttribute('aria-invalid', 'false');

        // Einmal gemeldet, prüft das Feld jede Änderung: wieder leer, wieder die Meldung.
        await fireEvent.input(eingabe, { target: { value: '' } });
        await waitFor(() => expect(screen.getByText('Bitte ausfüllen.')).toBeInTheDocument());
    });

    it('Checkbox: „Bitte bestätigen.“ beim Absenden, weg mit dem Haken', async () => {
        render(M3Checkbox, { props: { id: 'frist', label: 'Frist beachtet', required: true } });
        const box = screen.getByRole('checkbox', { name: /Frist beachtet/ });

        (box as HTMLInputElement).checkValidity();
        flushSync();
        expect(box).toHaveAccessibleDescription('Bitte bestätigen.');

        await fireEvent.click(box);
        await waitFor(() => expect(screen.queryByText('Bitte bestätigen.')).toBeNull());
    });

    it('Eine eigene Regel steht nach dem Verlassen da und hält das Formular auf', async () => {
        render(KlassenFeld, { props: { value: '' } });
        const feld = screen.getByLabelText<HTMLInputElement>('Klasse / Kurs *');
        await fireEvent.input(feld, { target: { value: '7' } });
        expect(feld).toHaveAttribute('aria-invalid', 'false');

        await fireEvent.focusOut(feld);
        expect(feld).toHaveAccessibleDescription(/Zweig/);
        expect(feld.checkValidity()).toBe(false);

        await fireEvent.input(feld, { target: { value: '7G' } });
        await waitFor(() => expect(feld).toHaveAttribute('aria-invalid', 'false'));
        expect(feld.checkValidity()).toBe(true);
    });
});
