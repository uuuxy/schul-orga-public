import { describe, expect, it } from 'vitest';
import { avatarFarbe, initialen, personen, rollenName } from './personen';

describe('personen', () => {
    it('nimmt nur Mitarbeiter und Administratoren, nach Adresse sortiert', () => {
        const liste = personen({ 'zoe@schule.test': 'staff', 'mueller@schule.test': 'teacher', 'anna@schule.test': 'admin', 'alt@schule.test': 'mitarbeiter' });
        expect(liste).toEqual([
            { adresse: 'anna@schule.test', rolle: 'admin' },
            { adresse: 'zoe@schule.test', rolle: 'staff' },
        ]);
    });

    it('nennt die Rollen wie die Oberfläche', () => {
        expect(rollenName('staff')).toBe('Mitarbeiter');
        expect(rollenName('admin')).toBe('Administrator');
    });
});

describe('initialen', () => {
    it('nimmt die Anfänge der Namensteile vor dem @, höchstens zwei', () => {
        expect(initialen('anna.berg@schule.test')).toBe('AB');
        expect(initialen('hans-georg_maier.x@schule.test')).toBe('HG');
        expect(initialen('admin@schule.test')).toBe('A');
    });
});

describe('avatarFarbe', () => {
    it('gibt derselben Adresse immer dieselbe Containerfarbe', () => {
        expect(avatarFarbe('anna@schule.test')).toBe(avatarFarbe('anna@schule.test'));
        expect(avatarFarbe('anna@schule.test')).toMatch(/^bg-(primary|secondary|tertiary)-container text-on-/);
    });
});
