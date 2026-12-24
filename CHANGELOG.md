# Changelog

All notable changes to Kerf are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow [Semantic Versioning](https://semver.org/).
Until 1.0.0, a minor version may change the chart values or the CRDs; the notes say how to upgrade.

To release: run `make changelog VERSION=X.Y.Z` for the changes since the previous release, then move the
`Unreleased` notes under a new `## [X.Y.Z] - YYYY-MM-DD` heading and curate them (this file is written by hand; the
command only prints a draft), commit, and push the tag `vX.Y.Z` (see
[docs/release.md](docs/release.md#releasing-on-github)). The release workflow fails for a final version without its
section here. The GitHub Release lists the same section as its highlights, followed by the changes grouped by type.

## [Unreleased]

## [0.6.0] - 2026-12-24

A minor release with no database migration, CRD change or new chart value. No upgrade is required for a running
installation: the changes are in the documentation site and the web UI development server.

### Security

- Web UI development server: Vite 7.3.8 fixes a remote code execution when the dev server is exposed to a network
  (GHSA-p4f5-76q4-ffq7). The released images do not run it.

### Changed

- Documentation site: `/docs/latest/` serves the pages of the newest release instead of redirecting to its version,
  and every version names that page as its canonical URL, so search results keep one address across releases.

## [0.5.6] - 2026-12-21

A patch release with no database migration, CRD change or new chart value. Upgrade the hub (web UI) with your
current values. The agents need no upgrade.

### Fixed

- Web UI: on the workload page, the Δ column of a container card overflowed into the next card when the Live column
  showed. Container cards now stack when the Live column shows, a narrow card scrolls sideways, and values such as
  `30 MiB` stay on one line.

## [0.5.5] - 2026-12-21

A patch release with no database migration, CRD change or new chart value. Upgrade the hub with your current
values; do not run the 0.5.4 hub on clusters with many CronJob pods. The agents need no upgrade.

### Fixed

- Recommender: the hub ran out of memory during a run on clusters with many short-lived CronJob pods (0.5.4). The
  metrics client reserved room for every step of the window for each series of a range query, also for a series
  with a few samples. The per-pod CronJob queries of 0.5.4 return thousands of such series, so one query reserved
  hundreds of MB. Each series now reserves only the samples it gets (#126).

## [0.5.4] - 2026-12-21

A patch release with no database migration, CRD change or new chart value. Upgrade the hub (hub and pricing)
with your current values. The agents need no upgrade.

### Fixed

- Hub, recommender and pricing: a metrics query that gets HTTP `502`, `503` or `504`, or a refused or reset
  connection, is retried one time after 2 s. A short restart of the metrics backend no longer fails a recommender
  run or logs a pricing warning. A `4xx` answer (for example `422` "not enough memory") is not retried. The first
  failure is logged at DEBUG only (#125).
- Hub and pricing: a cluster whose metrics cannot be reached, for example a cluster that is turned off at night,
  no longer logs a warning on each try for hours. The realized savings job (`realized savings: cluster`) and the
  pricing node discovery (`node discovery failed for a bound cluster`) now log the first failure of an outage at
  WARN, the next ones at DEBUG, and one INFO line `cluster is back` when the cluster answers again (#127).
- Recommender: the range queries no longer join each Job pod to its CronJob at every step. On clusters with many
  short-lived Job pods this join made one range query load every Job pod series of the window, and the metrics
  backend ran out of memory or rejected the query. The recommender now reads the pod-to-CronJob map once per run
  with an instant query, reads the usage of CronJob pods with a pod-name filter, and joins them in the hub. The
  recommendations do not change (#126).

### Documentation

- An example values file for the VictoriaMetrics k8s-stack as the metrics backend
  (`deploy/examples/victoria-metrics/values-k8s-stack.yaml`), with `vmsingle` memory sizing and `vmauth`
  availability guidance in the install and troubleshooting docs (#128, #124, #123).

## [0.5.3] - 2026-12-20

A patch release with no database migration, CRD change or new chart value. Upgrade the hub with your current values.
The agents need no upgrade.

### Fixed

- Hub: the 0.5.2 fix for tunnel warnings did not work behind Contour or another Envoy proxy. Envoy drops the body
  of a failed upgrade response, so the hub never saw `not the leader` and still logged a warning for each dial
  that reached the standby agent replica. The hub now treats every `503` answer to a tunnel dial as a possible
  standby: it dials again after 200 ms, and only 20 such answers in a row count as a failure (#121).

## [0.5.2] - 2026-12-20

A patch release with no database migration, CRD change or new chart value. Upgrade the hub with your current values.
The agents need no upgrade.

### Fixed

- Hub: in listen mode, a dial that reaches the standby agent replica (`503 not the leader`) is no longer a failure.
  The hub dials again after 200 ms, without backoff and without a log line. Before, with two agent replicas behind
  one Service, the hub logged about 300 `agent tunnel: connect failed` warnings per cluster and hour, and its
  backoff could leave a connection slot empty for up to 30 seconds. Only 20 such answers in a row (no leader
  reachable) count as a failure (#119).

## [0.5.1] - 2026-12-20

A patch release with no database migration, CRD change or new chart value. Upgrade the agents with your current
values. The hub needs no upgrade.

### Fixed

- Agent: a workload that another controller owns (a controller `ownerReference`, for example a Deployment of the
  VictoriaMetrics operator) is no longer patched. Its owner reverted every change, and the agent's drift repair
  re-applied it, so the two patched the Deployment in a loop and replaced its pods every few seconds. The change
  is now blocked with the new reason `ControllerOwned`, and drift repair skips such a workload (#117).

## [0.5.0] - 2026-12-16

A release with no database migration, CRD change or new chart value. Upgrade the hub with your current values.
The agents need no upgrade.

### Fixed

- Recommender: on VictoriaMetrics, a run with `recommender.endAlignment` shorter than the step (the quickstart
  uses 30s) now gets the data up to its end time. Before, VictoriaMetrics rounded the range query to whole steps
  and dropped up to one step of the newest data. Range queries whose start is not a multiple of the step now
  send `nocache=1`; aligned queries are unchanged and still use the VictoriaMetrics response cache (#114).

## [0.4.8] - 2026-12-15

A security patch release with no database migration, CRD change or new chart value. Upgrade the hub, pricing and
the agents (and the webhook, where you run it) with your current values: every image is rebuilt with Go 1.27.5.

### Security

- Build with Go 1.27.5, which fixes denial-of-service bugs in `net/http`, `net/http/httputil`, `mime/multipart`
  and `encoding/json` that the hub, agent, webhook and pricing servers use. Also update `golang.org/x/net` to
  0.64.0 (IDNA and HTTP/2 trailer CPU exhaustion), and `github.com/andybalholm/brotli` 1.3.0 and
  `github.com/klauspost/compress` 1.20.4 (crafted Parquet decompression in the pricing service) (#113).
- Web UI development tooling: pin `cross-spawn` 7.1.2 and `minimatch` 11.0.13 (used by eslint only; not part of
  the served UI) (#113).

## [0.4.7] - 2026-12-13

A patch release with no database migration, CRD change or new chart value. Upgrade the hub with your current values.
The agents need no upgrade.

### Fixed

- Recommender: data coverage, and so confidence, now counts only the steps in which the cluster had any usage
  data. Before, a cluster that is off at night or at weekends (power saving) got low confidence on every
  workload, because the off hours counted as missing data. The `samples` factor is unchanged, so a short
  window still gives less confidence (#111).

## [0.4.6] - 2026-11-30

A patch release with no database migration or CRD change. It adds two optional hub chart values. Upgrade the hub
with your current values. To check for updates from a private repository or an authenticated mirror, also set
`hub.updateCheck.existingSecret`. The agents need no upgrade, but upgrade them to keep one version everywhere.

### Added

- Update check: the hub can send a GitHub token with the releases request, for a private repository or an
  authenticated mirror. Create a Secret with the token and set `hub.updateCheck.existingSecret` (key
  `hub.updateCheck.existingSecretKey`, default `token`). Without a token, GitHub answers `404` for a private
  repository. Admin → Maintenance now names this fix when the check fails with a 404 (#109).

### Changed

- Release: the command-line tool is published for Linux only (amd64, arm64). On macOS, build it with
  `make build-cli` (#104).

## [0.4.5] - 2026-11-30

A patch release with no database migration, chart value or CRD change. Upgrade the hub with your current values,
then the agents: the rollback and guardrail fixes are in the agent.

### Fixed

- Health watch: a throttling rollback now needs a CPU limit that the change set or lowered. A change of CPU requests
  only can no longer cause one. The throttling window skips the first `health.minThrottlingWindow` (default 2m)
  after the change, which is container startup. The ratio must also be above the ratio of the same window length
  before the change. The `rolled_back` event adds `baselineRatio` (#98, #102).
- Agent: no change is applied to a workload whose current rollout is not complete and healthy, for example a new
  ReplicaSet that crash-loops. The decision is `blocked` with the new reason `RolloutUnhealthy`, and the agent
  tries again on the next reconcile. Before, the health watch blamed the change for the old failure and rolled it
  back with `Restarts` (#99, #100).
- Workload page: the container table shows the values that run now (**Live**, from the agent), next to the
  recommendation snapshot (**Before**) and the recommendation. A note says when the max-change guardrail applied
  only part of the change (#97, #101).

## [0.4.4] - 2026-11-26

A patch release with no database migration, chart value or CRD change. Upgrade the hub with your current values to
fix the capacity warnings at once. Upgrade the agents to report the cut lists directly.

### Fixed

- Capacity: a report that hit only the 500-item limit of blocking pods or PDBs no longer says that the totals may
  be low. The agent now reports which lists it cut (`truncatedLists`). The capacity page names the cut list, and
  the Trend banner and the `truncated` hours count only cuts of nodes or pod groups. For agents before 0.4.4 the
  hub infers the cut lists from their lengths, so the fix works with a hub upgrade alone.

## [0.4.3] - 2026-11-25

A patch release that changes only the web UI. No database migration, chart value or CRD change. Upgrade the hub
with your current values; the agents need no upgrade.

### Changed

- Policy editor: the **Exclude namespaces** field now says that the policy does not apply to these namespaces. The
  workload list warns when a policy turns a mode off with a selector that names no namespaces, workloads or labels,
  because such a policy turns Kerf off for every other workload.

## [0.4.2] - 2026-11-24

A patch release with one additive database migration (`0025_capacity_hourly`, applied when the hub starts) and no
chart value or CRD change. Upgrade the hub with your current values; the agents need no upgrade.

### Added

- **Capacity trend per cluster and node pool.** The cluster Capacity tab gains a Trend section: node count, requested
  and allocatable CPU, and requested and allocatable memory over 7 days, 30 days, 90 days or 1 year, on one time axis
  with zoom. A node pool filter shows one pool, and markers show the days Kerf applied, rolled back or released
  changes and the days a node pool was added or removed. The hub leader samples the agent's capacity report once per
  hour and keeps 400 days; history starts when the upgraded hub first runs. New endpoint
  `GET /v1/clusters/{cluster}/capacity/history` (viewer). Database migration `0025_capacity_hourly` (additive). See
  [Node savings](docs/node-savings.md#trend).

## [0.4.1] - 2026-11-23

A patch release: no chart value, CRD or database change. Upgrade the hub and the agents with your current values.

### Fixed

- **Agent readiness right after start:** `agent.clock-skew` and `policy.namespace-coverage` no longer stay
  `unknown` for up to 10 minutes when the agent starts before the hub responds (usual in listen mode). The agent
  runs its self-checks again as soon as the first hub response and the first namespace coverage arrive.
- **Saving cluster defaults a second time failed with `already_exists`:** `GET /v1/admin/policies` used only the
  first `type` of a repeated `?type=a&type=b`, so the cluster Settings tab never found the existing cluster default
  and tried to create it again. The hub now matches any of the given types.

### Documentation

- **Listen mode with Contour:** Contour passes the tunnel's WebSocket upgrade only on routes with
  `enableWebsockets: true`; the EKS guide had it as a default. The guide now has an `HTTPProxy` example.
- **GPU metrics with the VictoriaMetrics operator:** a `VMServiceScrape` for the DCGM exporter when the operator's
  Prometheus converter is off.
- **Readiness right after an agent starts:** why `agent.clock-skew` and `policy.namespace-coverage` can show
  `unknown` until the next self-check.

## [0.4.0] - 2026-11-22

### Added

- **Agent listen mode, for workload clusters that cannot reach the hub** ([#80](https://github.com/kerf-dev/kerf/issues/80)).
  Until now the agent always opened the connection to the hub. With `agent.hub.connect: listen` the hub opens the
  connections instead: it connects to the agent's tunnel endpoint (Service `kerf-agent-tunnel`, exposed with your
  load balancer or ingress), and the agent sends its normal requests back over those connections. The hub API, the
  agent token, the readiness checks and auto-patch work as in pull mode; only the direction of the TCP connection
  changes, so a network that allows only hub → workload cluster traffic is enough. The handshake is a WebSocket
  upgrade, so load balancers and ingresses that pass WebSockets pass it. Both sides authenticate: the hub presents a
  per-cluster tunnel token (Secret `agent.hub.listen.tokenSecret` on the agent, `hub.agentTunnels[].existingSecret`
  on the hub), and the agent presents its agent token on every request as before. Only the agent's leader replica
  accepts connections. New values: `agent.hub.connect`, `agent.hub.listen`, `agent.networkPolicy.ingress.tunnelFrom`
  and `hub.agentTunnels`; new agent flags `--hub-connect`, `--hub-listen-address` and `--hub-listen-token-file`. No
  database migration; pull mode stays the default.

### Documentation

- **When workload clusters cannot reach the hub** in
  [docs/install/eks.md](docs/install/eks.md#when-workload-clusters-cannot-reach-the-hub): the tokens, the agent and
  hub values, an internal ALB for the tunnel endpoint, and how to read the logs.

## [0.3.0] - 2026-11-09

### Added

- **Sign in with SAML 2.0** ([#65](https://github.com/kerf-dev/kerf/issues/65)). The hub is a SAML service provider
  next to OpenID Connect, with no extra component: `hub.auth.saml` (off by default) takes the IdP's metadata (a URL or
  a Secret), optional SP signing key and certificate from a Secret, the user name and groups attributes, and
  `roleMappings` like OIDC (team mappings included). The SP metadata is published at `/v1/auth/saml/metadata`, and
  the sign-in page shows **Sign in with &lt;name&gt;** next to the password form and the OIDC button. Assertions must
  be signed by default; the issuer, audience, destination, `InResponseTo`, `NotBefore` and `NotOnOrAfter` are
  checked with a configurable clock skew, and each assertion is accepted once by every hub replica (replay cache in
  PostgreSQL). The `RelayState` is bound to the browser with the `kerf_saml` cookie, which the web proxy forwards.
  The groups are read at each sign-in: a user removed from its groups is refused at the next sign-in and loses its
  sessions. The audit log records the IdP subject (NameID) and e-mail. Admin → Access marks SAML users. Database
  migration `0024_saml`; `GET /v1/auth/providers` gains `saml` and users gain `source: saml` (additive).

### Documentation

- **Sign in with SAML** in [docs/auth.md](docs/auth.md#sign-in-with-saml): the flow and its checks, the chart values,
  settings for Okta, Microsoft Entra ID and Keycloak, moving from Dex to native SAML, and troubleshooting (clock
  skew, wrong audience, missing groups).

## [0.2.0] - 2026-11-09

### Added

- **Dynatrace datasource (preview)** ([#66](https://github.com/kerf-dev/kerf/issues/66)). A new datasource type
  `dynatrace` reads a cluster's Kubernetes metrics from a Dynatrace environment with DQL: container CPU and memory,
  requests and limits, the workload of each container, restarts and OOM kills, node allocatable and the Smartscape
  node labels (both capacity-type labels). The recommender, the readiness checks, pricing, the usage charts and
  realized savings use it. The **Test** button shows the metric mapping and names each missing metric. Readiness gives
  Dynatrace remediations; HPA coupling is reported as unknown, and recommendations say when the throttling input is
  Dynatrace's derived ratio. Queries run as one batch per cluster per recompute and back off on HTTP 429.
- **Datasource tokens from a Kubernetes Secret.** A bearer datasource can name `auth.tokenSecret` instead of storing a
  token: the hub chart mounts the Secrets listed in `onboarding.datasourceSecrets`, and a rotated Secret is picked up
  without a restart.

### Documentation

- **Use Dynatrace as the metrics source** (`docs/install/dynatrace.md`): dual-write with the OpenTelemetry Collector
  or Grafana Alloy, or the native datasource, with the mapping from Kerf's series to Dynatrace metric keys, the gaps
  and the limits.
## [0.1.2] - 2026-11-09

### Documentation

- **Search engines can find the docs.** `robots.txt` now names a sitemap for the documentation of the latest release
  (`https://getkerf.dev/docs/sitemap.xml`, written by the Pages workflow) next to the homepage sitemap; the dev build
  and older versions are not advertised. The homepage's "Read the docs" button opens the documentation site, and the
  README opens with a link to [getkerf.dev](https://getkerf.dev).

## [0.1.1] - 2026-11-08

This release fixes what a first install on EKS showed ([#59](https://github.com/kerf-dev/kerf/issues/59)): Graviton
nodes priced, installs that need no hand-made token Secrets, readiness checks that tell the truth and can be re-run,
a bootstrap admin that must change its password, and install guides that match the chart.

**Upgrading from 0.1.0.** Nothing is required, but three defaults change for an existing install, and one note:

- `pricing.vmURL` now defaults to empty: pricing reads the node series through the hub
  (`hub.config.prometheusURL`) instead of `http://victoria-metrics.monitoring.svc:8428`. A value you set keeps working.
- In `global.mode: all` the chart generates the pricing and agent tokens (Secret `<hub name>-local-tokens`; in `hub`
  mode only the pricing token) and uses them, so the Secrets you created for 0.1.0 are no longer read unless you name them: `pricing.hub.tokenSecret.name`
  for pricing (any name), and `agent.hub.tokenSecret.name` for the agent with a name other than `kerf-agent-token`
  (in `mode: all` that name means the generated token; copy your token to a Secret with another name). An
  ExternalSecret setting keeps working. The old tokens stay valid until you revoke them in *Admin → Access*. Mode
  `spoke` is unchanged: the agent still reads `kerf-agent-token`.
- A generated bootstrap admin password must be changed at first sign-in. This applies to a new database only (the
  admin is created once, on an empty one); an admin that exists, or a password you supply, is not forced.
  `hub.auth.bootstrapAdmin.generate: false` keeps the old behaviour (no admin without a password of yours).
- `web.token` was already removed in 0.1.0. If you copied it from an install guide, delete it from your values; the
  guides no longer show it.

### Added

- **Graviton prices in the default static price table.** The price file baked into the pricing image now prices the
  `c7g`, `c8g`, `m7g`, `m8g`, `r7g`, `r8g` and `t4g` families (up to `4xlarge`; `t4g` up to `2xlarge`) in `eu-west-1`
  and `us-east-1`, on-demand and spot. Before, a cluster on Graviton nodes had every node skipped as `no-price`.
- **Re-check now.** The cluster page has a **Re-check now** button on the Overview card and the Readiness tab, and
  every readiness check shows when it ran ("checked 23 minutes ago"). A recompute (`POST /v1/admin/recompute`)
  also re-runs the hub's readiness checks, and every failing metrics check's remediation says how to re-check, so a
  fix no longer waits for the hourly check interval.
- **IRSA in the pricing guide.** `docs/pricing.md` explains how to give the pricing service its AWS role with IRSA
  (IAM policy, OIDC trust policy and the `pricing.serviceAccount.annotations` annotation), and when to choose it over
  EKS Pod Identity: organizations that block Pod Identity associations (`Cross-account pass role is not allowed`).

### Changed

- **`global.mode: all` installs need no token.** The chart generates the pricing token (modes `hub` and `all`)
  and the local agent's token (mode `all`) once, in the Secret `<hub name>-local-tokens` (kept across upgrades),
  and the hub accepts them at start-up. Pricing and the agent use them unless their `hub.tokenSecret` names
  another source: an ExternalSecret, `create`, or your own Secret (`name`; for the agent another name than
  `kerf-agent-token`). Revoking one in *Admin → Access* is final; delete the Secret and upgrade for new ones. With
  Argo CD or `helm template` (no Helm `lookup`), give pricing and the agent their own Secrets.
- **The generated bootstrap admin must change its password.** Without a password of yours, the chart generates
  one (Secret `<hub name>-bootstrap-admin`, kept) and the admin must change it at first sign-in
  (`mustChangePassword: true`). A password you supply (`existingSecret`, `externalSecret`) is not forced.
  `hub.auth.bootstrapAdmin.generate: false` keeps the old behaviour (no admin without a password).
- **`pricing.vmURL` defaults to the hub's metrics.** Empty (the new default of the `kerf` chart): pricing reads
  the node series from `hub.config.prometheusURL`, through the hub. A failed query names the URL and the setting
  that set it.
- **Install NOTES.** They mention Secrets Manager and ExternalSecrets only when the External Secrets Operator is
  configured, print the `kubectl create secret` command for every token Secret you have to create, and show
  how to read the generated admin password.

### Fixed

- **A missing token no longer fails silently.** An agent or pricing pod without its token Secret starts, logs
  `hub token missing: Secret <namespace>/<name> key <key>` at error level, and is not Ready until the token is
  there. Before, the agent ran without a token and pricing waited in `ContainerCreating`.
- **`metrics.freshness` tells absent series from stale ones.** A series without samples reads "no samples of … found
  in the last 1h" (`details`: `absent`), with a remediation for the missing scrape job or exporter, instead of
  "last sample is over 1h old".
- **`metrics.node-labels` judges each node by its newest `kube_node_labels` series.** After a kube-state-metrics
  allowlist change, the node's old series without the capacity type no longer fails it for up to an hour. Pricing
  node discovery uses a node's current series the same way. The readiness contract shows the same allowlist as the
  check (with `eks.amazonaws.com/capacityType`).
- **`metrics.scrape-interval` reports the real interval for new scrape jobs.** It is estimated over the time each
  series covers, not the whole 30-minute window: a job started 12 minutes ago at 30 s no longer reads as about 1m18s.
- **The `metrics.cadvisor` remediation keeps TLS verification on.** It scrapes cAdvisor through the API server proxy
  with the service-account CA (`ca_file`) instead of `insecure_skip_verify`, names the `nodes` and `nodes/proxy`
  RBAC the scraper needs, and shows the job for Prometheus and for Grafana Alloy.

### Documentation

- **Install guides.** The install guide for any cluster no longer tells you to create a `ui` token or set `web.token`,
  which the chart rejects; it sets `global.imageRegistry` and the web UI needs no token. A new page,
  [Install on an existing cluster](docs/install/single-cluster.md), covers one namespace with an in-cluster
  PostgreSQL, and one list of the kube-state-metrics collectors and node labels Kerf reads
  ([docs/install/any-cluster.md](docs/install/any-cluster.md#kube-state-metrics-requirements)).

## [0.1.0] - 2026-11-07

First public version.

### Added

- **Recommendations and savings (audit).** The hub reads container CPU and memory usage from Prometheus or
  VictoriaMetrics, recommends requests and limits per container, and prices the difference per node type
  (pricing service: AWS price list or a static price table).
- **Automation (`auto-patch`).** A per-cluster agent applies recommendations through `RightsizingPolicy`
  resources: in-place pod resize or a rollout, with guardrails, maintenance and freeze windows, and automatic
  rollback when a workload becomes unhealthy. A mutating webhook gives new pods the recommended resources.
- **Smarter recommendations.** HPA coordination (requests and the HPA target change together), JVM heap-aware
  memory, and zero-downtime handling of single-replica workloads and StatefulSets with `OnDelete`.
- **`kerf report`.** A command-line tool that runs the recommender against an existing Prometheus, VictoriaMetrics or
  Amazon Managed Service for Prometheus, without installing the hub: workloads sorted by monthly saving as a table, CSV,
  JSON or Markdown, with the hub's profiles, confidence and risk flags. Prices come from a static table or the AWS
  Pricing API, and a kubeconfig adds HPAs and JVM settings. Signed binaries for Linux and macOS (amd64, arm64) are
  attached to each release ([docs/cli.md](docs/cli.md)).
- **Web UI and admin area.** Workloads, recommendations, savings, policies, audit log; users and tokens;
  approve, apply and roll back from the UI.
- **Cluster onboarding.** An add-cluster wizard, per-cluster metrics sources and readiness checks
  (Registered → Agent connected → Metrics OK → Ready for audit → Automation ready).
- **Sign-in and access.** Signing in is always required: visitors without a session see only the sign-in page, and the
  hub answers `401` to every `/v1` request without a session or a bearer token (bearer tokens serve automation).
  Users sign in with a local password or with **OpenID Connect**: Okta, Microsoft Entra ID, Google, Keycloak, Dex or any
  OpenID Connect provider (authorization code flow with PKCE). Failed sign-ins get one answer whether or not the user
  exists, and the rate limits count real clients (see Security). Groups map to roles
  (`hub.auth.oidc.roleMappings`, a default role or deny); the role is re-read from the provider every
  `refreshInterval`, so removing someone from a group removes the role. IdP users are created at their first sign-in, and the audit log records their IdP
  subject and e-mail. `hub.auth.local.enabled: false` keeps passwords only for one break-glass admin. The
  client secret comes from a Secret; refresh tokens are stored encrypted and no token is ever logged. Settings
  per provider: [Sign-in and access](docs/auth.md#sign-in-with-openid-connect).
- **Teams and team-scoped access.** Admin → Teams defines teams by namespace selectors (names, globs, namespace
  labels, clusters) and an owner label on the workload or its namespace (`team` by default,
  `hub.config.teams.ownerLabel`); the workload's own label wins, and workloads in no team are "Unassigned". Users
  get `viewer` or `operator` on one or more teams in Admin → Access, and identity-provider users from group
  mappings with `teams:`; `admin` stays fleet-wide. The hub filters every list, count, total, detail and write by
  the caller's teams: other teams' workloads are not found, and approving or overriding them answers
  `403 scope_forbidden`. The audit log records the team that allowed each action (`actor.teams`). Opportunities
  filters and groups by team, the Overview shows savings by team, the workload page shows its team, and the weekly
  digest has a savings-by-team section. API `/v1/admin/teams`, `team` filters and `groupBy=team` on workloads,
  facets, the savings trend and realized savings. The agent reports workload and namespace labels and reads
  namespaces (RBAC). Database migration `0021_teams`. See [Teams](docs/teams.md).
- **Realized savings.** What the applied changes actually saved since they were applied: the requests released
  by every applied change (rollbacks and later increases subtract) × the replicas that ran × the node rates of
  the time, computed hourly by the hub leader. Shown as
  "Realized since <date>" on the Overview (total and a monthly chart) and on the workload page, always apart
  from the estimated savings, which are labelled "Estimated (if applied)". A node cost trend per cluster
  draws the hourly node cost and the requested/allocatable ratio next to the released requests (correlated, not
  caused). API `GET /v1/savings/realized`, `GET /v1/workloads/{id}/savings/realized` and
  `GET /v1/savings/realized/node-cost`, metrics `kerf_hub_realized_*` and a Grafana row; the method is in
  [docs/realized-savings.md](docs/realized-savings.md). Database migration `0016_realized_savings`.
- **Node savings estimate.** The cluster page has a Capacity tab: requested vs allocatable CPU and memory now
  and after the open recommendations, an estimate of the nodes each node pool needs (first-fit-decreasing bin
  packing of pod requests, priced per instance type), and the consolidation blockers that keep nodes from
  going away (PodDisruptionBudgets at zero, `karpenter.sh/do-not-disrupt` and `safe-to-evict=false` pods,
  local storage, node pool minimums, Karpenter `WhenEmpty` and zero disruption budgets, nodes with
  `scale-down-disabled`), each naming its object with a fix hint. The agent reads nodes, Karpenter
  `NodePool`/`NodeClaim` and the Cluster Autoscaler status ConfigMap read-only (RBAC: `get`/`list` on
  `karpenter.sh` node pools and node claims, `get` on that one ConfigMap); turn it off with
  `capacity.enabled: false`. API: `GET /v1/clusters/{cluster}/capacity`. The node cost trend on the Overview
  shows the estimated hourly node cost as a dashed "Estimate" level. See
  [docs/node-savings.md](docs/node-savings.md).
- **Effective AWS prices from the Cost and Usage Report.** The pricing service can read your CUR 2.0 export
  (AWS Data Exports, Parquet in S3), through Athena or directly from S3, and price nodes at the rate you paid
  over the last 30 days, with Savings Plans and Reserved Instances amortised. Instance types without usage keep
  the list price; an unreadable report falls back to list prices with a `pricing.coverage` readiness warning.
  The workload's savings estimate and Admin → Pricing show where each rate comes from (`cur`, `list`, `spot`,
  `static`) and the period it covers. Off by default (`pricing.cur.source`); see docs/pricing.md for the IAM
  policy and the Data Exports settings. The cost series carry a `source` label.
- **GPU visibility.** Workloads that request `nvidia.com/gpu` show their GPU utilisation and memory (from the
  NVIDIA DCGM exporter), what the GPUs cost (the price of each GPU node times the workload's share of its GPUs) and a
  status: idle (95th percentile utilisation under 5 %) or under-used (under 40 %, or under 30 % of the GPU memory),
  with a direction: time-slicing or MIG, a smaller GPU type, or scale to zero. Opportunities has a GPU filter, the
  workload page a GPU panel, and the readiness check `metrics.dcgm` says exactly which DCGM series are missing.
  Visibility only: Kerf changes no GPU request. Needs database migration `0020` (the hub applies it) and, for GPU
  prices, the pricing service on a version that exports `kerf_gpu_hourly_cost_usd`. See [docs/gpu.md](docs/gpu.md).
- **Notifications.** Admin → Notifications sends the events that matter (a change applied, rolled back, failed
  or blocked, a cluster losing readiness, automation paused or resumed) to **Slack**, **Microsoft Teams**
  (Workflows webhook) or a **generic webhook** signed with HMAC-SHA256 (`X-Kerf-Signature`, a versioned JSON payload
  documented in `docs/contracts/notifications.md`), routed by rules on event type, cluster and namespace patterns.
  A weekly digest (day, time and time zone are yours) sums up estimated savings, the week's realized savings, the top opportunities, the changes
  and the clusters that need attention. Webhook URLs and secrets are encrypted at rest and never returned; the hub
  leader sends with retries and exponential backoff for an hour, a per-channel rate limit, a "Send test" button and
  the last delivery status per channel. Channels can also come from the chart (`hub.notifications`). Metrics
  `kerf_notification_deliveries_total` and `kerf_notification_last_success_timestamp_seconds`, and the alert
  `KerfNotificationDeliveryFailing`.
- **Copy as a patch.** A **Copy as…** menu on the workload page and on the Opportunities bulk bar turns the
  recommended values into a strategic merge patch, a `kubectl patch` command, a Kustomize `patches:` entry or a
  Helm values snippet, for one workload or a selection, so teams that keep their manifests in Git can make the
  change through their own pull request. Viewers can select rows and copy too. See
  [Copy a recommendation as a patch](docs/copy-as-patch.md).
- **Maintenance page and update check.** Admin → Maintenance lists the version of every component (each hub
  replica, the web UI, the pricing service, and the agent and webhook pods of every cluster) and flags
  mismatches. Once a day the hub checks the public GitHub releases of kerf-dev/kerf for a newer stable version
  and shows the release notes and `helm upgrade` commands; "Check now" runs it at once. It is on by default and
  sends nothing about the installation; turn it off with `hub.updateCheck.enabled: false`. Metric
  `kerf_update_available{current,latest}` and the alert `KerfUpdateAvailable` (severity `info`).
- **Install.** One Helm chart (`kerf`, `global.mode: hub | spoke | all`) with zone spread,
  autoscaling, External Secrets, Postgres over verified TLS, ingress, NetworkPolicies, alerts and Grafana
  dashboards. The hub runs highly available (leader election on Postgres).
- **One-command quickstart.** `hack/quickstart.sh` creates a kind or k3d cluster, installs Kerf with demo workloads and
  a generated usage history, and prints the URL and the admin password of a UI that shows priced recommendations
  (`hack/quickstart.sh down` removes everything). It uses the chart values `values-quickstart.yaml`
  (`quickstart.enabled`: a bundled dev-only PostgreSQL, VictoriaMetrics and kube-state-metrics, the demo workloads
  and their history) and `webhook.tls.selfSigned` (a webhook certificate made by the chart, no cert-manager).
  The values schema refuses both unless `dev: true`. See [docs/quickstart.md](docs/quickstart.md).
- **Release.** Multi-arch images (`linux/amd64`, `linux/arm64`) with SBOM and provenance, signed with cosign,
  and OCI Helm charts, published to GitHub Container Registry.
- **Artifact Hub.** The chart carries the metadata Artifact Hub shows (images, CRDs with examples, the changes of the
  release and the cosign signature, see [Verify the signatures](docs/release.md#verify-the-signatures)). Every
  release pushes `artifacthub-repo.yml` as the `artifacthub.io` tag of the chart repository, and CI runs `ah lint`
  (`make charts-ah-lint`).
- **Documentation site.** The documentation is published at [getkerf.dev/docs](https://getkerf.dev/docs/), built from
  `docs/` with search, a version switch (`dev`, and one version per minor release) and light and dark themes that
  match the site. Pages cover the concepts (modes, policies, apply strategies, guardrails, rollback, HPA, JVM,
  approve once, GitOps), operating Kerf (upgrade, backup, alerts and dashboards, readiness, troubleshooting),
  installing on any cluster, a comparison and an FAQ. The chart values, custom resources and hub API reference pages
  are generated from `values.schema.json` and the chart values, `api/v1alpha1` and `api/openapi/hub.yaml`
  (`make docs-generate`); CI fails when they are out of date.

### Security

- The web image now runs on `nginx:1.30-alpine-slim` (the stable nginx line) instead of `nginx:1.29-alpine`, which no
  longer receives fixes. This removes about fifty high-severity and one critical finding in OS packages that nginx does
  not need. Every image's base is pinned by digest, so Dependabot proposes the update when a base image is rebuilt.
- Updated `golang.org/x/net` to 0.62.0, which fixes a high-severity vulnerability in the Go images.
- The release workflow scans every image with Trivy and stops before publishing when it finds a critical or high
  vulnerability that has a fix.
- Sign-in rate limits per client address can no longer be dodged with a forged `X-Forwarded-For`: the web proxy
  sends the client it sees, and the hub uses the last entry. Behind an ALB or ingress controller, set
  `web.trustedProxies` so the limits count real clients.
- Updated `github.com/go-jose/go-jose/v4` to 4.1.6, which fixes a high-severity vulnerability in the JOSE and JWT
  handling used by OIDC sign-in.
