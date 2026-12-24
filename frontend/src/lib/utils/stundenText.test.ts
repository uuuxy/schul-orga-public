import { describe, expect, it } from 'vitest';
import { stundenText, wahlText, zeitText } from './stundenText';

describe('stundenText', () => {
    it.each([
        ['3', '3. Stunde'],
        ['5.', '5. Stunde'],
        ['1-4', '1.–4. Stunde'],
        ['7.-8.', '7.–8. Stunde'],
        ['3 – 3', '3. Stunde'],
        ['nach der Pause', 'nach der Pause'],
        ['', ''],
        [undefined, ''],
    ])('%s wird %s', (eingabe, text) => {
        expect(stundenText(eingabe)).toBe(text);
    });

    it('nimmt bei der Wahl nur, was gewählt ist', () => {
        const wahl = { is_single_hour: true, single_hour: '2', start_hour: '3', end_hour: '4' };
        expect(wahlText(wahl)).toBe('2. Stunde');
        expect(wahlText({ ...wahl, is_single_hour: false })).toBe('3.–4. Stunde');
    });

    it('hängt die Uhrzeiten an, wenn beide da sind', () => {
        expect(zeitText('1-4', '08:00', '11:25')).toBe('1.–4. Stunde, 08:00–11:25 Uhr');
        expect(zeitText('', '08:00', '11:25')).toBe('08:00–11:25 Uhr');
        expect(zeitText('2', '08:00', '')).toBe('2. Stunde');
    });
});
