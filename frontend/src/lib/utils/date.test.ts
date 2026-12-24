import { describe, expect, it } from 'vitest';
import { formatDate } from './date';

describe('formatDate', () => {
    it('zeigt Tag und Uhrzeit, auf Wunsch nur den Tag', () => {
        // Ohne Zeitzone gilt die Ortszeit, der Test ist also überall derselbe.
        expect(formatDate('2023-10-05T14:30:00')).toBe('05.10.2023, 14:30');
        expect(formatDate('2023-10-05T14:30:00', false)).toBe('05.10.2023');
    });

    it.each([null, undefined, '', 'gestern'])('zeigt für %j einen Strich', (wert) => {
        expect(formatDate(wert)).toBe('–');
    });
});
