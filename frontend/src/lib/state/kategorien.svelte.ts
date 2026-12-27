/**
 * kategorien.svelte.ts – die Antragsarten mit ihrer Farbe, einmal geladen für alle Seiten. Die
 * Schulleitung pflegt sie unter Einstellungen → Kategorien.
 */
import { taskService } from '#lib/api/taskService.ts';
import type { Category } from '#lib/models/task.ts';

const OHNE_FARBE = '#9e9e9e';

class Kategorien {
    #liste = $state.raw<Category[]>([]);
    #anfrage: Promise<void> | null = null;
    laedt = $state(false);
    fehler = $state(false);

    /** Wer sie zuerst braucht, lädt sie; bis dahin ist die Liste leer. */
    get liste(): Category[] {
        if (!this.#anfrage && !this.fehler) queueMicrotask(() => void this.laden());
        return this.#liste;
    }

    laden(): Promise<void> {
        return (this.#anfrage ??= this.#holen());
    }

    async #holen(): Promise<void> {
        this.laedt = true;
        try {
            this.#liste = await taskService.listCategories();
            this.fehler = false;
        } catch {
            this.fehler = true;
            this.#anfrage = null; // „Erneut versuchen“ fragt noch einmal
        } finally {
            this.laedt = false;
        }
    }

    /** Holt sie frisch; bis sie da sind, steht die alte Liste. */
    neuLaden(): Promise<void> {
        this.#anfrage = null;
        return this.laden();
    }

    farbe(name: string): string {
        return this.liste.find((k) => k.name === name)?.color ?? OHNE_FARBE;
    }
}

export const kategorien = new Kategorien();
