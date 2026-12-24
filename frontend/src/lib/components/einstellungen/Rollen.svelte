<!-- Rollen.svelte – Rollen & Rechte als Personenliste wie „Personen mit Zugriff“ in Google
     Drive: Avatar, Adresse und die Rolle als Menü, darin auch „Rechte entfernen“. Hinzugefügt wird
     über einen Dialog. Die eigene Rolle steht ohne Menü da: Niemand kann sich selbst die
     Administration nehmen (der Server antwortet sonst 403). -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import { bestaetigen } from "#lib/state/bestaetigenState.svelte.ts";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { einstellungenApi } from "#lib/api/einstellungen.ts";
    import type { Einstellungen } from "#lib/state/einstellungen.svelte.ts";
    import { ROLES } from "#lib/constants/roles.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import ListenZeile from "#lib/components/ui/ListenZeile.svelte";
    import Menue, { type MenueEintrag } from "#lib/components/ui/Menue.svelte";
    import PersonHinzufuegen from "./PersonHinzufuegen.svelte";
    import { SONDERROLLEN, avatarFarbe, initialen, personen, rollenName, type Person } from "./personen";

    let { daten }: { daten: Einstellungen } = $props();

    const liste = $derived(personen(daten.rollen));
    let hinzufuegen = $state(false);

    const rolleSetzen = (adresse: string, rolle: string, meldung: string) => daten.aendern(() => einstellungenApi.setzeRolle(adresse, rolle), meldung);

    async function entfernen(adresse: string) {
        const frage = { titel: `Rechte für ${adresse} entfernen?`, text: "Die Person kann danach nur noch, was eine Lehrkraft kann. Steht sie nicht unter Lehrkräfte, kann sie sich nicht mehr anmelden.", bestaetigen: "Entfernen" };
        if (await bestaetigen(frage)) await rolleSetzen(adresse, ROLES.TEACHER, `${adresse} hat keine Sonderrechte mehr.`);
    }

    function eintraege(person: Person): MenueEintrag[] {
        const rollen = SONDERROLLEN.map((r) => ({
            label: r.label,
            gewaehlt: person.rolle === r.value,
            aktion: () => {
                if (person.rolle !== r.value) void rolleSetzen(person.adresse, r.value, `${person.adresse} ist jetzt ${r.label}.`);
            },
        }));
        return [...rollen, { label: "Rechte entfernen", trenner: true, aktion: () => void entfernen(person.adresse) }];
    }
</script>

<Liste titel="Personen" anzahl={liste.length} leer={liste.length ? undefined : "Noch niemand."}>
    {#snippet aktion()}
        <Button variant="tonal" onclick={() => (hinzufuegen = true)}>
            <Icon name="person_add" />
            Person hinzufügen
        </Button>
    {/snippet}
    {#each liste as person (person.adresse)}
        {const ich = $derived(person.adresse.toLowerCase() === authState.email.toLowerCase())}
        <ListenZeile titel={person.adresse} text="{rollenName(person.rolle)}{ich ? ' · Sie' : ''}">
            {#snippet vorne()}
                <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full text-sm font-medium {avatarFarbe(person.adresse)}" aria-hidden="true">
                    {initialen(person.adresse)}
                </span>
            {/snippet}
            {#snippet hinten()}
                {#if !ich}
                    <Menue label="Rolle von {person.adresse}" eintraege={eintraege(person)}>
                        {#snippet ausloeser(verbindung)}
                            <button {...verbindung} type="button" class="btn-icon shrink-0" title="Rolle ändern" aria-label="Rolle von {person.adresse} ändern">
                                <Icon name="arrow_drop_down" groesse={24} />
                            </button>
                        {/snippet}
                    </Menue>
                {/if}
            {/snippet}
        </ListenZeile>
    {/each}
</Liste>

{#if hinzufuegen}
    <PersonHinzufuegen onspeichern={(adresse, rolle) => rolleSetzen(adresse, rolle, `${adresse} ist jetzt ${rollenName(rolle)}.`)} onclose={() => (hinzufuegen = false)} />
{/if}
