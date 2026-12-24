/**
 * ansteuern.ts – Wer aus einer Mail kommt, landet beim Antrag statt bei der Liste:
 * /meine-antraege?antrag=7 rollt zu diesem Antrag, sobald er geladen ist, und umrandet ihn.
 */
import { page } from "$app/state";
import type { Attachment } from "svelte/attachments";

export const ansteuern =
    (id: number): Attachment<HTMLElement> =>
    (el) => {
        if (Number(page.url.searchParams.get("antrag")) !== id) return;
        el.setAttribute("aria-current", "true");
        el.scrollIntoView({ block: "center" });
    };
