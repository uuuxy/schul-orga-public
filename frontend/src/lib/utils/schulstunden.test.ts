import { describe, expect, it } from 'vitest';
import { stundenZu, uhrzeitenZu } from './schulstunden';

describe('uhrzeitenZu', () => {
    it.each([
        ['1', { von: '08:00', bis: '08:45' }],
        ['1-4', { von: '08:00', bis: '11:25' }],
        ['5 – 8', { von: '11:45', bis: '15:20' }],
        ['1./2. Stunde', { von: '08:00', bis: '09:30' }],
        ['13', null],
        ['1-', null],
        ['nach der Pause', null],
        ['', null],
    ])('%s', (stunden, zeiten) => {
        expect(uhrzeitenZu(stunden)).toEqual(zeiten);
    });
});

describe('stundenZu', () => {
    it.each([
        ['08:00', '08:45', '1'],
        ['08:00', '11:25', '1-4'],
        ['07:30', '14:00', '1-6'], // vor der ersten Stunde los, in der Mittagspause zurück
        ['09:35', '11:00', '3-4'], // beginnt in der Pause
        ['17:00', '19:00', '11-12'],
        ['18:00', '20:30', ''], // die 12. Stunde endet um 18:10, das zählt nicht
        ['19:00', '21:00', ''], // abends ist keine Schulstunde
        ['11:00', '09:00', ''], // Ende vor dem Anfang
    ])('%s bis %s', (von, bis, stunden) => {
        expect(stundenZu(von, bis)).toBe(stunden);
    });
});
