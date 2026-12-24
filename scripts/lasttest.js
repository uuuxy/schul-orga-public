// lasttest.js – hält Schul-Orga eine ganze Schule aus? 100 Lehrkräfte schlagen ihre Anträge nach und
// stellen neue, 5 aus der Schulleitung arbeiten im Eingang. Gegen einen Server für die Entwicklung
// (docs/DEVELOPMENT.md), nie gegen den der Schule:
//
//   k6 run -e BASE_URL=http://localhost:8080 scripts/lasttest.js
import http from 'k6/http';
import { check, sleep } from 'k6';
import { vu } from 'k6/execution';

const BASIS = __ENV.BASE_URL || 'http://localhost:8080';

export const options = {
    noCookiesReset: true,
    scenarios: {
        lehrkraefte: { executor: 'constant-vus', vus: 100, duration: '45s', exec: 'lehrkraft' },
        schulleitung: { executor: 'constant-vus', vus: 5, duration: '45s', exec: 'schulleitung' },
    },
    thresholds: {
        http_req_failed: ['rate<0.01'],
        http_req_duration: ['p(95)<500'],
        checks: ['rate>0.99'],
    },
};

// Je virtueller Person eine Anmeldung, wie im echten Betrieb.
const sitzung = {};

function anmelden(name) {
    if (sitzung.kopf) return true;
    const antwort = http.post(`${BASIS}/api/auth/imap-login`, JSON.stringify({ username: name, password: 'lasttest' }), { headers: { 'Content-Type': 'application/json' } });
    if (!check(antwort, { angemeldet: (r) => r.status === 200 })) return false;
    sitzung.kopf = { headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': antwort.cookies.csrf_token[0].value } };
    return true;
}

const holen = (pfad) => check(http.get(`${BASIS}/api${pfad}`, sitzung.kopf), { [`${pfad.split('?')[0]} geladen`]: (r) => r.status === 200 });

export function lehrkraft() {
    if (!anmelden(`last${vu.idInTest}@schule.test`)) return sleep(1);
    holen('/categories');
    holen('/tasks/mine');
    if (vu.iterationInScenario % 5 === 0) {
        const termin = new Date(Date.now() + 21 * 86_400_000).toISOString().slice(0, 10);
        const antrag = {
            title: `Lasttest ${vu.idInTest}-${vu.iterationInScenario}`, category: 'Sonstiges', class: '7G1', due_date: `${termin}T00:00:00Z`,
            description: 'Ein Antrag aus dem Lasttest.', details: '{}', schedule_matched: true, compliance_verified: true,
        };
        check(http.post(`${BASIS}/api/tasks`, JSON.stringify(antrag), sitzung.kopf), { 'Antrag angenommen': (r) => r.status === 201 });
    }
    sleep(3 + Math.random() * 3);
}

export function schulleitung() {
    if (!anmelden('admin@schule.test')) return sleep(1);
    holen('/tasks?status=active');
    holen(`/termine?von=${new Date().toISOString().slice(0, 10)}`);
    sleep(2 + Math.random() * 2);
}
