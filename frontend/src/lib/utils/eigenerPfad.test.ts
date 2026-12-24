import { describe, expect, it } from 'vitest';
import { eigenerPfad } from './eigenerPfad';

describe('eigenerPfad', () => {
    it.each(['/dashboard', '/antrag/7/bearbeiten?zurueck=%2F', '/meine-wuensche#oben'])('geht nach %s', (ziel) => {
        expect(eigenerPfad(ziel, '/')).toBe(ziel);
    });

    it('kürzt eine ganze Adresse des eigenen Programms auf ihren Pfad', () => {
        expect(eigenerPfad(`${location.origin}/dashboard?id=1`, '/')).toBe('/dashboard?id=1');
    });

    it.each([
        null, '', 'https://boese.example', '//boese.example', '/\\boese.example', 'javascript:alert(1)',
        'data:text/html,<script>alert(1)</script>', 'http://[::1', `${location.origin}.boese.example`,
    ])('geht nicht nach %s', (ziel) => {
        expect(eigenerPfad(ziel, '/meine-antraege')).toBe('/meine-antraege');
    });
});
