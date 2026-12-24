import { describe, expect, it } from 'vitest';
import { antragsart } from './categories';

describe('antragsart', () => {
    it('kennt Symbol und Erklärung der mitgelieferten Arten', () => {
        expect(antragsart('Tagesexkursion')).toEqual({ icon: 'directions_bus', text: 'Mit der Klasse den ganzen Tag unterwegs' });
    });

    it('gibt einer Art, die die Schule selbst angelegt hat, ein allgemeines Symbol', () => {
        for (const name of ['Elternabend', '', 'tagesexkursion', '__proto__', 'constructor']) {
            expect(antragsart(name)).toEqual({ icon: 'label', text: '' });
        }
    });
});
