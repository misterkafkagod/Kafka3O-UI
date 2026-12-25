# Kafka3O UI

**Kafka3O is a multi-cluster console for Apache Kafka.** One web page shows all your clusters side by side:
their health, topics, messages, consumer lag, Kafka Connect, backups and metrics. You can also make the
usual operator changes there, with roles, Production safeguards and an audit trail.

This repository holds the web UI, written in React and TypeScript. It also holds the specs for the whole
solution, in [`spec/`](spec/).

| Repository | What it is |
|---|---|
| **Kafka3O-UI** (this one) | The browser console |
| [Kafka3O-Gateway](https://github.com/misterkafkagod/Kafka3O-Gateway) | The Gateway (one per Kafka cluster), and the Console that handles sign-in, roles, Production rules and audit |
| [Kafka3O-cli](https://github.com/misterkafkagod/Kafka3O-cli) | `kafka3o`, the same information and actions in a terminal |

## How it fits together

```
   Browser (Kafka3O-UI)          kafka3o CLI
            │                         │
            └──────────┬──────────────┘
                       │ HTTPS: session cookie + CSRF
              ┌────────▼─────────┐
              │  Kafka3O Console │  sign-in (local or Cognito), roles, Production rules,
              │                  │  emergency mode, audit trail (SQLite)
              └────────┬─────────┘
                       │ mutual TLS: the Console vouches for the user
          ┌────────────┼────────────┐
   ┌──────▼─────┐ ┌────▼───────┐ ┌──▼─────────┐
   │ Gateway A  │ │ Gateway B  │ │ Gateway …  │  one small, stateless Gateway per cluster;
   └──────┬─────┘ └────┬───────┘ └──┬─────────┘  it holds the Kafka connection and credentials
       Kafka A      Kafka B       Kafka …        (+ Kafka Connect and S3 storage for backups)
```

The browser never talks to Kafka. Each Gateway checks the user's role again before acting, so a Gateway
alone cannot be used to get around the Console.

## Features

### See every cluster at once
- Cluster overview with live health: Gateway reachable, Kafka reachable, broker count. One slow or failed
  cluster never hides the others.
- Brokers, controller, and per-broker configuration.
- Search for a topic by name across all clusters.

### Topics and messages
- Topic list with partitions, replication factor and approximate message count, with a filter and
  optional internal topics.
- Topic page: partitions (leader, replicas, in-sync replicas, offsets), configuration, consumers and backup.
- Read the latest messages, or start from a partition and an offset or a timestamp. Values show as text,
  JSON or base64, with the key and headers.
- Bounded search in keys and values.
- Copy a link that opens one exact message.
- Produce a test message with a key, value and headers.

### Consumer groups
- Group list with state, members and total lag. Each group has a page with offsets and lag per topic and
  partition.
- See which groups read a topic and how far behind they are.
- Reset a stopped group's offsets to earliest, latest or a timestamp. You see a preview first.

### Changes to Kafka
- Create and delete topics. Deleting asks you to type the topic name.
- Edit topic and broker configuration. Sensitive settings and settings that need a restart are protected.
- Add partitions and move replicas between brokers, and follow reassignments while they run.
- Every change shows whether it succeeded, failed, or may have been applied.

### Kafka Connect and backups
- Connectors and tasks with their state and errors. Pause, resume and restart them.
- Continuous topic backups to S3-compatible storage, set up from the topic's Backup tab: start point,
  compression, file size, flush time.
- Restore a backup into its topic: all of it, a time range, or chosen partitions. You can follow the
  progress.

### Metrics
- Metrics tab per cluster, all reported by Kafka itself: broker disk use, partition health, largest topics,
  throughput, consumer lag per group, controller quorum, leader balance, and Connect and backup health.
- Download them as CSV or JSON. The Gateway also exposes them to Prometheus.

### Security and governance
- Sign in with a local account or with Amazon Cognito SSO. Sessions expire, end on sign-out, and administrators can revoke them from the CLI.
- Roles **VIEWER**, **OPERATOR** and **ADMIN**, granted for all clusters or for one cluster, to users or to
  Cognito groups.
- **Production clusters are read-only** until an ADMIN of that cluster turns on **emergency mode**. The
  ADMIN gives a reason and confirms their identity again: their password, or a new sign-in at Cognito.
  For 30 minutes the cluster shows **Production · Emergency mode** with a countdown, and changes are
  allowed. The server enforces this rule, not only the UI.
- Audit trail of sign-ins, access changes, denied actions and every Kafka change, with the reason. You can
  filter it and export it as CSV.
- Administration page for accounts, access and cluster environments. Only administrators see it.

### Comfortable to use
- Consistent navigation with breadcrumbs and tabs. Every page has a direct link.
- Responsive layouts and keyboard access. Every theme is checked for contrast.
- Light or dark mode, color themes, font, text size and density, remembered in your browser.

## Two ways to run it

**Secured (recommended).** The UI goes through the Kafka3O Console, which handles sign-in, roles, Production
rules and audit. Build it with `VITE_KAFKA3O_CONSOLE_SECURED=true` and serve it in front of the Console. See
[Setting up Kafka3O in another environment](https://github.com/misterkafkagod/Kafka3O-Gateway/blob/main/deploy/kubernetes/secured-test/NEW-ENVIRONMENT.md)
in the Gateway repository.

**Direct to the Gateways (local development).** Without the secured build, the UI reads
[`public/config.json`](public/config.json) and calls each Gateway over HTTPS with its token. This mode has
no users, roles or audit.

```json
{ "gateways": [ { "id": "dev", "name": "Dev", "url": "https://localhost:8081" } ] }
```

## Develop

Requires Node 24.21 or later.

```bash
npm install
npm run dev          # Vite dev server on http://localhost:5173
npm test             # Vitest + Testing Library; Gateways and the Console are faked with MSW
npm run typecheck
npm run build        # type-check, then the production bundle in dist/
VITE_KAFKA3O_CONSOLE_SECURED=true npm run build   # bundle for the secured Console
```

Stack: React 19, React Router, TanStack Query, Vite and TypeScript. Tests sit next to the file they test
(`*.test.ts(x)`).

## Go console and pipeline

The console is being rebuilt in Go with [templ](https://templ.guide) (F73, milestones M26–M32). The Go server
`kafka3o-ui` already serves the React build and relays the Console API. Pages are ported to Go one at a time.

The delivery pipeline uses Go 1.26.12 only. Run these commands in order from a clean checkout; every one must
pass. Node is not needed.

```bash
test -z "$(gofmt -l cmd internal web)"                              # formatting
go vet ./...
go run github.com/a-h/templ/cmd/templ@v0.3.1118 fmt -fail web       # templ formatting
go run github.com/a-h/templ/cmd/templ@v0.3.1118 generate && git diff --exit-code   # generated code is committed and current
go test ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...               # 0 called vulnerabilities
CGO_ENABLED=0 go build -trimpath -o kafka3o-ui ./cmd/kafka3o-ui
```

Until M32 the React build (`npm run build`) is made outside the pipeline, and `KAFKA3O_UI_REACT_DIR` points the
server at it. It is not part of the Go pipeline.

The server's settings are environment variables. They hold addresses, origins and file paths, never secrets:

| Variable | Meaning |
|---|---|
| `KAFKA3O_UI_LISTEN` | Plain HTTP address, loopback only (default `127.0.0.1:5173`) |
| `KAFKA3O_UI_TLS_LISTEN`, `KAFKA3O_UI_TLS_CERT_FILE`, `KAFKA3O_UI_TLS_KEY_FILE` | Optional TLS listener, for any non-loopback address |
| `KAFKA3O_UI_CONSOLE_ORIGIN`, `KAFKA3O_UI_CONSOLE_CA_FILE` | The Console's HTTPS origin and the only CA trusted for it |
| `KAFKA3O_UI_PUBLIC_ORIGINS` | Extra HTTPS origins served by a reverse proxy (comma-separated) |
| `KAFKA3O_UI_REACT_DIR` | The React build served for pages not yet ported (until M32) |

## Specs

The specs cover the whole solution: UI, Gateway, Console and CLI.

- [`spec/ROADMAP.md`](spec/ROADMAP.md): vision, features, milestones and backlog
- [`spec/FUNC-SPEC.md`](spec/FUNC-SPEC.md): behaviors and acceptance criteria per feature
- [`spec/TECH-SPEC.md`](spec/TECH-SPEC.md): stack, conventions, structure and testing
- [`spec/phases/`](spec/phases/): plan and review of every phase

## License

[Apache-2.0](LICENSE)
