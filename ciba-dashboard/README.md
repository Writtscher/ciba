# ciba-dashboard

Spring Boot service (Kotlin, Gradle) for the CIBA playground. Every page requires a login in
the Keycloak realm `ciba` with the confidential client `ciba` (OIDC authorization code flow).
The start page `/` (Thymeleaf template `index.html`) shows the username of the logged-in user and
a logout button. Logout ends the Keycloak session as well (OIDC RP-initiated logout) and returns
to the start page, which leads to the login again.

The service plays both roles of the CIBA flow from `ciba-keycloak`:

- **Agent:** logs in on one instance, enters a customer's username in Keycloak and waits there.
  After the customer approves, the agent is logged in as the customer. The ID token then carries
  the actor claim `act` with the agent, and the start page shows "Agentenmodus".
- **Customer:** logs in on a second instance and opens `/ciba`. The page polls `/ciba/requests`
  every 2 seconds, which calls the realm's CIBA request API with the customer's access token,
  and shows a pending request with **Bestätigen** and **Ablehnen**.

## Run locally

1. Start Keycloak with the realm `ciba` (see `ciba-keycloak/README.md`): `docker compose up --build`
   in the monorepo root (Keycloak on http://localhost:8080).
2. Start the service: `./gradlew bootRun` (http://localhost:8081).
3. Start a second instance for the customer: `SERVER_PORT=8082 ./gradlew bootRun`.
4. Customer: in one browser, open http://localhost:8082, log in as `max.mustermann` / `123456`
   and open "Anmeldeanfragen von Agenten" (`/ciba`).
5. Agent: in a **separate** browser session (e.g. a private window), open http://localhost:8081,
   log in as `max.mustermann.agent` / `123456` and enter `max.mustermann`.
6. Customer: click **Bestätigen**. The agent's page continues and shows
   "Angemeldet als max.mustermann".

Browsers do not separate cookies by port: both instances share Keycloak's cookies on
`localhost`. Agent and customer therefore need separate browser sessions. The service's own
session cookie is named per port (`CIBA_MS_8081`, `CIBA_MS_8082`).

## Configuration

| Environment variable | Default                              | Purpose                   |
|----------------------|--------------------------------------|---------------------------|
| `CIBA_ISSUER_URI`    | `http://localhost:8080/realms/ciba`  | Issuer of the realm       |
| `CIBA_CLIENT_SECRET` | `ciba-local-secret`                  | Secret of client `ciba`   |

The default secret is the local value from `ciba-keycloak/terraform/environments/local/terragrunt.hcl`; do not
use it outside local development.

## Build

```bash
./gradlew build   # compile and test
```
