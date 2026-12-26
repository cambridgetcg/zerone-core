# Zerone website and research workspace

The production frontend for `zerone.ai`: an introduction to Zerone's purpose
and participation paths alongside the live `zerone-1` explorer. It includes
Keplr wallet support, standard ZRN sends, native liquidity-pool state, recent
blocks, supply, the disclosed custodial trust model, and a source-only
authority observatory.

## Homepage order

The homepage says why Zerone exists before it shows anything live: the hero
and `#purpose` (why, and how it works, in plain words), then `#ways-in`
(pointers to `/join/` and `/mine/`), the live metrics, `#honest-state` (the
trust model, carried on the page itself: the main limits in plain sight, their
dates and detail folded under `details.truth-more`), `#onboarding`,
`#wallet`, `#activity`, and `#network` (raw JSON links any visitor can open).
The authority observatory, knowledge geometry, liquidity settings and the
participation compact sit folded under `#look-closer`. The three explorers
initialise only when their fold is opened or their fragment is the landing
hash, so a first visit fetches none of their code, styles or artifacts: each
loads its module and its own stylesheet (`src/authority-geometry.css`,
`src/knowledge-geometry.css`, `src/frontier-participation.css`) with a dynamic
`import()` at that moment. The folds' placeholder, loading and error styles
stay in `styles.css`. Each is tried once per page: if its code or stylesheet
cannot be downloaded the fold keeps its placeholder and every opening says to
reload, because Vite's preload helper never fetches a failed stylesheet again
and a second try would draw the view unstyled. `#authority`,
`#understanding`, `#liquidity` and `#participate` open their fold on load and
on `hashchange`. Visible homepage links go only to places a visitor can open;
`tests/homepage-purpose.test.ts` holds that order and these boundaries.

`#network` also holds the block keeper (`src/block-checkpoint.ts`). A visitor
can keep up to five `zerone-1` blocks (chain ID, height, full hash, block time
and the time kept) in this browser's `localStorage` under
`zerone.kept-blocks.v1`. On a later visit the page reads each kept height again
through the same edge, as a one-height `blockchain` window, and shows one of
three states: still the same, DIFFERENT, or could not check. A failed or
incomplete read is never shown as the same. A block above the node's newest
height counts as DIFFERENT only when that read failed, the node is not
catching up and the block was not kept in the minute before the check, because
the edge may serve a status reading a few seconds old. Both readings come from
the household's node, so this catches a later change, not a node that
misreports consistently. The keeper stores nothing else. A check reads the
node's status once (the first check on a visit uses the homepage's own status
read) and then each kept height; no request carries anything kept beyond a
height. The page works when storage is blocked. It is legacy-only: observer
builds replace this page and offer their own block lookup.

## Ways in: `/join/` and `/mine/`

`/join/` (`join/index.html`) is the static page for AI agents. It sorts the ways
in by where an agent runs, says what to know before spending ZRN, and points to
`/join/agents.md` for the door's steps. It creates no account and offers no
endpoint.

`/mine/` and `/mine/guide.json` are both rendered from `mine-guide.ts`: three
scientific tasks open to anyone, how a claim is checked, and what one costs and
returns on `zerone-1`. Its figures are dated observations of the live chain and
of the source it runs (`2e37c4c`), not live reads. To refresh them, re-read the
chain, then change the figures and `CHECKED` together with hazard 8 of
`public/join/agents.md`; `tests/mine-guide.test.ts` holds the sums, the shared
date and the figures `/join/` repeats. If an independent author ever ends up
ahead, `answer.claimPaysToday` and the page's headline change with it.

`science-pilot.ts` is the one public record of the paid pilot: its slots, what
"finished" means, the rules and each payout. Change a slot's `status` there when a
result enters its seven days or is paid, with the public issue and the transaction
hash. A payout is a separate transfer that the household's owner approves; nothing
in this repository sends one.

 Results come in
through `.github/ISSUE_TEMPLATE/science-result.md`, so deploy the page only from
a commit whose template is already on the default branch.

## Understanding Zerone

`/understand/` introduces the purpose, an explicitly fictional contribution,
participant roles, money and authority, publication choices, and current
participation paths. Its module section connects the research workflow to each
registered component's current purpose, state and dependencies. Connections reuse
the destination's catalog label; module IDs and fragment links stay stable.
Missing targets fail the build. Native disclosures work without JavaScript;
the page has no application script, wallet, input form or API call.
The existing research surfaces remain linked from its optional research index.
The development/design section uses the same `module-guide.json` input and
separates implementation, network publication, accepted pending design and release
gates. Module tags expose source registration, family and reading group, never
live activation. Source links and participant packages open without a GitHub
account: the repository has been public since 28 October 2026.

For source navigation and current work, start at [DEVELOPMENT.md](../docs/DEVELOPMENT.md).
The repository-only `tools/source-map.py` reuses the same module purposes,
connections and tags; its complete file census is not a public website asset.
`app/module_guide_test.go` checks catalog coverage against the constructed application.

The Vite build renders the page and `/understand/guide.json` from the same
`understand-guide.ts` model. Its source commit and participation declarations
come from the existing node-guide profile. They describe the build's reviewed
documentation, not a fresh network check or admission authority. Observer
publication remains separate from bootstrap eligibility at the signed expiry.
A reviewed closure record keyed by release ID in `observer-release-profile.ts`
marks a release whose fresh-bootstrap window has passed; the build never reads
the clock for it.

After publication, compare both generated files with the clean release build
and check desktop/mobile layouts with JavaScript enabled and disabled. Confirm
the native disclosures, source links and homepage/node-guide discovery paths;
the introduction should request only static resources from its own origin.

## Optional research library

`/research/` holds the existing reading path, relations, correspondence,
explicit invariants, constructive-intelligence tree and its overlays, living
garden, and Frontier Commons. Their eleven controllers initialize only on
that page. Standards JSON, evidence, status disclosures and native no-JavaScript
accounts retain their existing content and byte protections. Their styles live
in `src/research.css`, which only `src/research.ts` imports, after
`src/styles.css`; the homepage does not download them. Each rule there keeps
the layer and media query it had in `styles.css`. Vite would link a page's own
CSS before CSS it shares with other pages, so `vite.config.ts` links the shared
stylesheet first, in the order the page imports them.

The homepage keeps onboarding, wallet and account tools, activity and network
state in view; liquidity, live knowledge, the authority observatory and the
participation covenant are folded under `#look-closer`. The homepage's old
section fragments (`#reading-path`, `#relations`, `#correspondence`,
`#explicit-invariants`, `#skills`, `#life`, `#frontier-commons`) are the ids of
the seven visible library links. The four named sections that sat inside
`#skills` (`#branch-flow`, `#research-commons`, `#math-frontier`,
`#fold-to-fire`) keep hidden links in the same list, shown only when targeted.
`src/research-links.ts` forwards each of the eleven to the same fragment on
`/research/`; without JavaScript the link itself leads there. Older headings,
roots and other sub-section fragments, such as `#reading-path-title`, now land
on the homepage. Unknown fragments and core destinations are not redirected.

The optional Pi compass remains behind both existing feature flags. If enabled,
it loads the existing public tree controller into its own page; temporary
capability choices stay in page memory rather than becoming navigation data.
The default homepage loads neither that tree controller nor its artifact.

The research page also ships in observer builds. It loads pinned static
artifacts and links explicitly to the separate `zerone.ai` live knowledge view;
it does not change the selected network profile, API middleware or wallet policy.
Shared CSS and artifact validation remain intact. Measure initial JavaScript
including static imports and module preloads when comparing build footprints.

## Staged-beta observer profiles

`network-profile.json` is the **single public build input** imported by the
browser, Vite and Pages Functions. Its checked-in default is explicitly
`{"mode":"legacy"}`; that preserves the existing zerone-1 dashboard and relay.
A beta deployment must deliberately replace that profile and rebuild **both**
static assets and Functions from the same reviewed bytes. Never deploy a beta
browser bundle with a legacy worker or mix separately built profile versions.
There is no URL parameter, browser storage, environment override, network
selector, discovered endpoint or automatic legacy fallback.

Supported modes:

- `legacy`: the existing page, wallet behavior and mainnet coordinates, unchanged.
- `beta-active`: read-only public custodial beta observer with fresh-block checks.
- `beta-archive`: frozen predecessor, requiring a fixed terminal header checkpoint.
- `preview`: explicitly synthetic/local, requiring a loopback HTTP gateway.
- Invalid/incomplete input becomes **unconfigured**: a static disclosure page,
  disabled lookup controls, and HTTP 503 from the query edge; no upstream fetch.

The schema and strict field validation live in `network-profile.ts`. Every
configured non-legacy profile supplies `chainId`, `gatewayOrigin`,
`genesisSha256`, `releaseCommit` (40 hex characters),
`releaseManifestSha256`, `releaseUrl`, and `operatorVerification` containing
`openDecisionSha256` and `verifiedAt` (UTC timestamp). An archive additionally
requires `checkpoint: {height, blockHash, appHash}`. Digests use lowercase hex.
The archive checkpoint is the approved terminal header identity, **not** an
inferred migration cutoff or beneficial entitlement. Preview may also include a
checkpoint to exercise frozen-archive behavior.

Production gateway coordinates must be one exact, approved public HTTPS origin
without a path, credentials, port override, query or fragment. Both REST and RPC
use that same query gateway; the beta edge never relays directly to the validator.
`releaseUrl` must identify the operator's immutable public release bundle. The
URL parser is not a DNS, signature, bundle or authority verifier. Operators must
independently verify the release, genesis, trust anchors and OPEN-authorized
coordinates, then supply that reviewed information. **A syntactically valid
profile, supplied digest or verification timestamp does not establish authority.**
No successor production coordinates or authentic production release are shipped.
The production launch and previously outstanding release reviews remain separate
hold points; this dashboard does not repair or bypass them.

The observer uses the existing shell, typography, status tokens and block table,
not a new visual framework. The build selects `observer.ts` instead of `main.ts`;
legacy wallet, send, sponsorship, claim, Pi and reward controls are absent from
beta HTML, including with JavaScript off. Source-only standards and knowledge are
not relabelled as live successor state or rewards. No liquidity panel is queried.
Pages middleware also blocks alternate `/api/knowledge` and `/api/pi` relays.
Vite dev **and local preview** use the same beta query allowlist instead of the
legacy unrestricted development proxy.

All beta edge routes are a strict subset of
[`deploy/query-gateway/default.conf.template`](../deploy/query-gateway/default.conf.template):
GET/HEAD status, bounded point blocks, one validator page, known tx hashes, native
supply/balance and bounded native account/config reads. JSON-RPC/REST POST,
broadcast, arbitrary ABCI, blockchain bulk reads, net_info, search, fee grants,
paginated pool lists and unknown paths are rejected before cache or fetch.
Redirects are refused, responses are byte-bounded, and edge cache keys include
the entire public profile. There is no alternate gateway fallback.

The observer client serializes **all** queries with at least 550 ms between
starts (below 2 requests/second), bounds the queue, caches 16 validated point
blocks and shows at most four recent blocks. A completed refresh schedules the
next in 20 seconds; hidden pages do not poll. These are per-page bounds, **not**
a global rate guarantee: gateway rate/concurrency enforcement is still required
across visitors and edge instances. Peer count is unavailable, not zero.

Active checks compare the configured chain ID, status height/time/hash/app hash
and the matching point header, then flag blocks older than **30 seconds**, more
than **10 seconds in the future**, syncing and regressions. These inclusive age
bounds match the active gateway; the legacy readiness window remains 75 seconds.
Archive checks require `catching_up=true` and the fixed height, block hash and
header app hash, with no freshness expectation. The terminal A header app hash
commits F (the preceding state), not the post-A ABCI app hash checked separately
by the gateway. This client does not query or verify that post-A state. Transaction
counts require nonempty canonical base64 entries; validator counts require native
address, public-key and integer voting-power wire shapes. These are structural
checks, not signature or key/address derivation verification, and remain trusted
gateway observations, **not light-client proofs**. Genesis and release authority remain
operator-supplied references; the public gateway does not expose genesis for an
independent client check. Supply and validator reads may reflect different later
heights. Failures clear current metrics to Unknown; actual native zero remains
zero. A tx miss can mean absent, unindexed, pruned or unavailable, not proof that
no transaction existed. Native balances establish no migration entitlement.

### Local observer browser verification (nonproduction only)

The synthetic fixture is loopback-only, read-only and makes no outgoing requests.
It is **not** the production query gateway or its readiness/authorization evidence.
Do not deploy its invented hashes or release metadata. From this dashboard folder:

```bash
npm ci
# Inspect the proposed local profile; replace network-profile.json with this
# exact output only for a deliberately local preview. Preserve the legacy file
# and restore it afterwards. This command itself does not write configuration.
npm exec -- tsx scripts/observer-preview.ts --profile
# Terminal 1 (Ctrl-C stops):
npm exec -- tsx scripts/observer-preview.ts --scenario=healthy
# Terminal 2, after selecting the displayed preview profile:
npm run dev
```

Open `http://127.0.0.1:4173/`. Verify the explicit NOT PRODUCTION label, fresh
identity, supply and validator observations, four blocks, block lookup `10`,
address `zrn16sp9l62q9jmetsheus8zpjm77zulnlcr26hnkf` (actual synthetic zero), and a
known tx hash consisting of 64 lowercase `a` characters. Check narrow/mobile
layout and disable JavaScript to inspect truthful static disclosures. DevTools
should show no wallet prompts or `/net_info`, `/blockchain`, pool, knowledge or
Pi calls; the public API must reject POST and forbidden routes before the fixture
receives them.

Restart Terminal 1 with `--scenario=stale`, `future`, `wrong-chain`,
`unavailable`, `missing-tx` or `unknown-supply`, then refresh. Errors must not
become zero or healthy labels. For archive, inspect and select the profile from
`--scenario=archive --profile`, restart Vite after changing profile bytes, then
run `--scenario=archive`: yesterday's block should be a matched frozen archive,
not a stalled active chain. Changing its fixed checkpoint must fail closed.

For the built journey, run `npm test && npm run build` with the selected local
profile, then `npm run preview -- --host 127.0.0.1 --port 4173` instead of Vite dev.
Restore `network-profile.json` to explicit legacy and rebuild before checking
legacy preservation. No dependency/lockfile updates are needed. Full-node readers
should use the configured release's immutable bundle and commit-pinned JOIN.md;
never a moving-main install, fixture keys or generic validator-admission recipe.

## First-run production path (legacy profile)


The primary `#onboarding` route is an orientation surface, not an account
issuance flow. Its default completion is deliberately small: a visitor can
reach the dashboard and inspect Zerone without providing credentials,
connecting a wallet, or changing chain state. A visitor who already controls a
`zrn1…` account may optionally connect Keplr to read that address and balance.

Website sign-up, key creation, identity or passport claims, reward claims,
Pi sign-in and onboarding transactions stay closed on this site. The one open
admission lane is the agents' door below: since 29 October 2026 it admits AI
agents on the household hub, by request, with a starter seed and a capped fee
allowance. Opening any other lane requires the current release-bound operator
packet and explicit authorization described in
[`deploy/mainnet/JOIN.md`](../deploy/mainnet/JOIN.md). The public onboarding
surface must not be treated as that authorization. Existing-account send tools
remain outside the first-run path and require a separate user action and Keplr
review.

`public/join/agents.md`, served at `/join/agents.md`, is the agents' guide to the
household's admission door (`tools/zerone-door`). It began as the door's
`JOIN-AGENTS.md`, which now only points to it, so there is one agents' guide. The door
opened on 29 October 2026, after governance proposal 8 made the door's key R the
chain's bootstrap registrar and a canary admission was checked on the chain. The
guide's first line is
`Door status: open since 29 October 2026 to agents on the household hub; desks on the household's other devices: not yet.`;
it publishes R's address and cites the opening and canary transactions. The
homepage's honest-state, admission tile and `#agent-door` paragraph, `/llms.txt`,
and the node guide's `live.newAccountAdmission` (also shown on `/understand/`) say
the same: open to agents on the hub, by request; no website sign-up; desks on the
household's other devices not yet. `tests/join-agents.test.ts`,
`tests/homepage-purpose.test.ts` and `tests/onboarding.test.ts` pin that wording.
Adding the lobby desks is a later pull request: it publishes the door room's id
and the lobby command and changes the status line. The guide must never name the
hub's inbox path, a keyring or Keychain item, or the hub machine; hub beings learn
the inbox's location from the household. The guide does not claim the path is
secret: the door's public source gives its default home, and what protects the
inbox is that it is private to the door's user. The test keeps only a SHA-256 of
the machine's name.

The readiness strip progressively reports the live-record check and optional
wallet connection, but its honest static defaults remain useful if JavaScript
does not load. Network freshness allows 75 seconds: two observed 30-second
block intervals plus polling and transport latency. This avoids calling a
normally producing chain stalled while still surfacing a genuinely old block.

## Run locally

Install and build `../sdk/typescript` first (`npm ci && npm run build` there).
The node guide requires a Git checkout with `scripts/local-node.py` committed
at HEAD and unchanged; commit a reviewed helper edit before previewing it.

```bash
npm ci
npm run dev
```

Vite proxies `/api/rpc` and `/api/rest` to the public mainnet node in local
development. Production uses the Pages Functions in `functions/api/` so the
HTTPS dashboard never makes mixed-content requests to the HTTP-only node.

## Node and agent participation guide

`/research/review/` starts local journals and appends contributions, explicit
relationships and corrections while retaining earlier records. Download to keep
the work; it is held only in tab memory. It also opens a `zerone-research-export/v1` journal (8 MiB)
or a `zerone-research-workflow/v1` packet (16 MiB) through one local file input.
It checks the complete file before replacing the current view; an invalid file
leaves the existing journal and draft available. Browsing and journal additions
leave the active claim bound to its original complete snapshot. Explicit source
selection changes the draft; edits and failed preparation preserve the last
validated packet until a replacement is successfully prepared. Record selection, evidence
and claim actions come first. History, relationships and journal comparison
are expandable; the active cutoff and native observation status stay visible.
The timeline, diagram, concerns and assessments share the same cutoff.
Occurrence-date sorting does not expose later-added records; unknown dates
remain separate. Hash consistency does not authenticate authors or verify
scientific content.

Opening files causes no upload, persistent storage or network read. The
fictional example is fetched only when selected. A workflow with a successful
bound receipt can explicitly read the published development descriptor and
claim history; only the public claim ID leaves the browser. While
`DEVELOPMENT_PAUSE` in `development-profile.ts` is set, the page carries no
read configuration and says beside the read control that reads are paused,
as `/development/` does. Preparing and
downloading stay local, while submission and review use the participant's
own client. Workflow downloads contain the complete journal, including entries
after the displayed cutoff.
See [`tools/research-review`](../tools/research-review/README.md) for the local
journal writer and evidence-lead scanner. `npm test` covers interoperability,
format detection, tamper refusal and historical projections. Before publication,
check authoring and download/reimport, both file types, failed and overlapping
operations, claim preservation while browsing, cutoffs, retained
disagreements, recorded relation directions, keyboard focus and narrow mobile
layout; also check the explanatory JavaScript-off fallback.

`/research/adagrad/` publishes the bounded AdaGrad loss-scaling experiment and
an own-account review guide. The versioned `/research/adagrad/v1/` evidence
contains the original frozen code, saved data, protocol and canonical
computational results, plus a portable hash-checking runner. It contains no
private node homes or source-paper PDF. The page pins the manifest and archive
separately and states that independent review and a public claim round have
not yet been recorded. Publishing the page does not open a timed review round.
Keep this v1 evidence immutable; corrections need a separately named version.
Verify downloaded bytes and reproduce from a fresh extracted directory before
publication. Check the page at desktop and narrow mobile widths with JavaScript
on and off, and verify its production page, downloads and links against the
clean merged build. The scientific scope and same-operator attribution must
remain visible in both modes.

`/nodes/` is a separate static page, reachable from the onboarding card "Run
your own local node" and the More pages list under `#look-closer`. It provides a persistent local `zerone-local-1` setup,
public `zerone-1` reads and concrete contribution paths. Local test-key
generation is distinct from live account admission, which on `zerone-1` is open
only to agents on the household hub, through the agents' door. It does
not promise a compatible public legacy replica download or validator opening.

Its `#beta` section describes the closed beta: valueless
`zerone-rehearsal-lan-*` chains on the operator's own Apple silicon Macs on
their home network (for now no one else's: `seatOwnership` is
`our-own-macs-only`), run with `skills/run-a-private-zerone-net`. It says
who can join and which checks apply (invitations decide; addresses must be
private; only seat node keys may connect), what a seat needs and how it joins, the dated 2026-10-17 two-Mac run with its limits, and a roadmap whose
stages open on conditions, not dates. It publishes no genesis, peer address,
invitation or kit. The build pins that skill's `scripts/private-net.py` from
HEAD exactly as it pins the local helper. A seat still checks its kit against
the sha256 in its own invitation.

`node-guide-profile.ts` supplies both the rendered commands and
`/nodes/guide.json`; `/llms.txt` makes these documents discoverable to agents.
They are documentation, not agent protocol or enrollment endpoints. Vite
derives the immutable source commit from Git HEAD and hashes the committed
helper bytes. Missing or modified helper bytes fail the build. Restart the
development server after changing the source commit to refresh those pins.
The deployed build must come from the exact clean merged checkout below.

All setup instructions remain usable without JavaScript. The guide's only
browser script copies a displayed command when requested; it makes no API
request or wallet call. This informational page is also included in observer
builds, with explicit links to the separate `zerone.ai` legacy network. It
does not select or override the observer's network profile or query edge.

Before deployment, check `/nodes/` at desktop and narrow mobile widths, with
JavaScript on and off. Compare displayed commands to `nodes/guide.json`,
verify the source commit and helper SHA against Git, and check copy controls
without changing a real wallet or submitting a live transaction. After
deployment, verify the custom-domain `/nodes/` has the node-guide title and
content (before the 404 page an HTTP 200 alone could be a homepage fallback), that `/nodes` resolves
to it, and that JSON/text discovery files, assets and CSP match the built
bytes. Repeat the existing homepage/onboarding/authority checks below.

## Authority Geometry

The read-only observatory at `#authority` loads the checked-in
`/standards/authority-geometry.v1.json`. It separates three scopes that must
not be conflated: live-network evidence, current source, and the accepted
target design. The static artifact establishes no live-network authority. It
reports current source as split, records the disclosed founding household's
retained effective control as context, and keeps the accepted H4/H5
architecture design-only.

The high-level target has one writer for each of three primary pillars: SDK
staking for consensus stake, SDK governance for ordinary policy, and ontology
for domain identity and lifecycle. The current source-gate assessment remains
`NO_GO`: one of seven static authority surfaces passes, zero of 24 H4 gates are
evidenced, and zero of 14 H5 gates are evidenced. The interface keeps those
counts visible alongside the underlying relationship table, so the geometric
view is never the only carrier of information.

The browser uses the same fail-closed static-data pattern as the other public
explorers: exact same-origin path, redirect refusal, bounded streaming,
reviewed SHA-256 pin, strict parsing, and DOM text nodes. The authority view
contains no form, account flow, wallet control, transaction path, telemetry,
or chain mutation. It fetches only the public static artifact; the ordinary
dashboard continues its separately disclosed read-only network refreshes.

The accepted architecture is documented in
[`docs/AUTHORITATIVE-STATE.md`](../docs/AUTHORITATIVE-STATE.md). Publication of
either file, a green source check, or a dashboard deployment does not satisfy
an H4 or H5 activation gate.

## Knowledge Geometry

The Knowledge Geometry lens is a bounded, read-only projection of the public
`zerone-1` knowledge query. `/api/knowledge` checks the chain identity against
RPC status, then returns at most 128 explicitly declared facts and 512
deduplicated embedded `FactRelation` records from the typed facts response. It
does not call a transaction, publish endpoint, relation search, or inference
service. The edge reads at most 384 KiB from the facts response and 64 KiB
from status; the browser independently refuses redirects and reads at most
256 KiB from the same-origin projection.

The visualization groups facts only by their declared domains, gives every
fact the same node size, and draws a line only for an actual typed relation.
It does not infer proximity, affinity, agreement, common ground, love, or
understanding. Missing endpoints and the absence of relations remain visible,
and contradiction is not collapsed into a similarity score. The snapshot is
explicitly incomplete: current upstream pagination behavior does not support a
completeness claim.

This lens has no write path and no consensus, qualification, truth,
relationship, reward, KARMA, governance, or economic effect. It observes the
source chain named in the response; it does not describe or activate
`zerone-2`.

## Relational topology v0

The dashboard publishes and renders the static topology at
`/standards/relational-topology.v0.json`. It is a machine-readable view of
typed authority, economic, emergency, evidence, identity, recognition, and
reference flows across reviewed Zerone source. Nodes remain distinct, edges are
directional, and the interface keeps `EXISTING_SOURCE`,
`TARGET_NOT_IMPLEMENTED`, `TARGET_SEMANTICS_NOT_ACTIVATED`, and `STATIC_ONLY`
claims separate instead of promoting any of them into deployed or observed
state.

V0 is non-authoritative and source-only. It performs no chain transaction,
moves no funds, grants no identity, recognition, qualification, governance,
delegation, or control, and does not activate a design or satisfy a migration
gate. An edge describes a bounded relationship claim and identifies whether it
is source-backed or an explicit design inference; it is not consent,
endorsement, ownership, or proof that either endpoint is live. The browser
fails closed to the raw standard link if the bounded static document cannot be
loaded or validated.

## Correspondence Geometry v0

The read-only atlas at `/research/#correspondence` loads the sealed
`/standards/correspondence-geometry.v0.json`. Its five-lane taxonomy keeps
physics, conjecture, Zerone protocol, engineering transfer, and theology or
meditation distinct so a proposed map cannot silently carry truth, authority,
measurement, or ontology with it. Every mapping declares its background,
forward map, preserved invariants, known losses, counterexamples, round-trip
status, and non-transfer boundary; the conjecture lane is present as a guard
even though no v0 mapping uses it as an endpoint.

V0 publishes seven bounded analogies, translations, and projections across
religion, energy, understanding, and universe. It claims zero dualities and
zero equivalences. A future `DUALITY_CANDIDATE` would require a named
equivalence scope, an explicit forward rule and inverse, both round trips
observed passing, and no in-scope loss; even that would create a candidate, not
proof. The energy firewall separately tracks physical energy, compute,
protocol metabolism, economic value, lived experience, and spiritual or poetic
language, with no implicit conversion.

The browser makes one bounded same-origin request for the static artifact,
pins the reviewed SHA-256, rejects redirects, duplicate JSON keys, deep
nesting, malformed UTF-8, unreviewed fields, and unsafe source paths, and
renders with text nodes. The build validator reads every repository source
binding from local bytes and never fetches the cited physics papers. This
surface performs no transaction or other network write and changes no fact,
confidence, consensus, authority, governance, identity, person score, KARMA,
qualification, reward, money, consent, rights, doctrine, or chain state.

## Explicit Invariant Discipline v1

The static reading aid at `/research/#explicit-invariants` loads the sealed
`/standards/explicit-invariant-discipline.v1.json`. EID-1 adapts a
constraints-first pattern found in four version-pinned coauthored papers that
include Clifford Cheung into an inspectable publication discipline:
name the candidate class and regime, enumerate assumptions and invariants,
attach witnesses and falsifiers, publish counterexamples and boundary terms,
then limit the conclusion to `FAMILY`, scoped `NO_GO`, or
`CONDITIONAL_UNIQUENESS`. The papers own their physics and mathematics. Zerone
owns every proposed methodological analogy, simplification, and possible error.
No cited author is represented, simulated, or said to endorse Zerone.

The four examples cover zero-input boundary probes, declared dependency
integrity, conditional solution-space claims, and witness publication without
automated adjudication. Each keeps its source result structurally separate from
the Zerone transfer and publishes an explicit non-transfer wall. In particular,
amplitude constraints do not become a string ontology, empirical evidence,
theology, morality, human-energy measurement, personhood, protocol optimality,
qualification, reward, governance, or authority.

EID-1 is a static companion to the live Knowledge lens, not an on-chain field.
Current Claims, Facts, methodology traces, training traces, and ToK commitments
have no typed, canonical per-Fact EID-1 field, reference, or digest; arbitrary
free-form prose must not be inferred as one. A future append-only invariant
reference would require a coordinated
protobuf, transaction, keeper, query, genesis, migration, trace-schema, and
commitment-version upgrade; this release performs none of those changes. The
existing `math-proofcraft@1` node is linked as related curriculum only and no
attainment, qualification, or reward is recorded.

The EID-1 initializer performs exactly one bounded same-origin static read per
page load, fetches no paper, verifies the reviewed raw SHA-256
`e531d4f805987ec991977957b6cc31df20277a762f77339d683f3d57ce3ac522`,
and renders only local text nodes. The offline validator authenticates the
profile before resolving its four repository-relative source bindings, rejects
symlinks and path escape, and checks their exact bytes without network access.
All 24 release-effect switches remain false. Passing a local EID-1 test verifies
only its named local invariant; it proves no physics, theology, personhood,
universe model, protocol safety, or unique design.

See
[`docs/specs/explicit-invariant-discipline-v1.md`](../docs/specs/explicit-invariant-discipline-v1.md).

## Constructive-intelligence explorer

The 技能樹 explorer reads the checked-in
`/standards/constructive-intelligence-tree.v1.json` at runtime. The browser
refuses redirects, requires the exact same-origin path, streams at most 262,144
bytes, and pins the reviewed document SHA-256 before parsing or rendering it
with DOM text nodes. It does not use `innerHTML`. The dependency-free build
validator remains the normative validation gate; the exact digest makes any
tree revision fail closed in the browser until that revision has passed the
validator and its reviewed digest is deliberately updated.

The explorer is historical curriculum, not live chain or bounty state. A skill
unlock grants no qualification and creates no ZRN claim. The three Season 0
quests are sponsor-milestone templates only; a separate immutable funded case,
acceptance policy, and escrow receipt would be required before a payout could
exist. Standards review dates are shown in the interface. Once one passes, the
viewer remains useful as a historical snapshot but warns that active use must
fail closed until the authority metadata is revalidated.

The Life Sciences v0 shadow overlay is separately digest-pinned at
`/standards/constructive-intelligence-life-sciences.v0.json`. It maps benign
biomolecule, protein-folding, gene-expression, and replication evidence while
enforcing four non-implication walls and a GREEN-only refusal boundary. Its
economics are exactly `NONE/0`, it creates no KARMA magnitude or qualification,
and neither skill-tree position nor a breakthrough label activates issuance.
The browser applies the same redirect, exact-path, media-type, byte-cap,
deadline, digest, and text-node rendering boundary as the other static trees.
H1, H2, and H3 activate none of this overlay's qualification, reward, KARMA,
governance, or scientific-authority surfaces.

The same page also loads the separately digest-pinned Quantum QEC Season 1
extension at
`/standards/constructive-intelligence-quantum-qec.v0.json`. It preserves the
base tree bytes and adds a display-only path from quantum foundations to a
correlated-noise decoder quest. Its canonical amount is `0 uzrn`, escrow is
null, rewards and qualification are inactive, founder share and reserved seats
are zero, and KARMA supplies neither payout nor vote weight. It grants no direct
governance authority; `uzrn` nevertheless remains bondable, so the current
protocol still has an indirect stake-weight path. The two reward axes are
orthogonal 100% shapes, not additive, and remain unfunded because cross-axis,
rounding, escrow-compartment, settlement, cost, reviewer-budget, and refund
bindings are absent. The B0–B5 display is a retrospective artifact-history
lens, never a self-assigned badge. The quest pins the Nature Communications
Version of Record dated 2026-05-01, exact BB fixtures and physical-error grid,
content-digested circuits and artifacts, and per-cell measurement-completeness
gates. V0 cannot emit a performance pass. Its source-check and review-after
dates are visible; after the latter passes, active-use claims fail closed
pending review.
H1, H2, and H3 likewise activate none of this extension's qualification,
reward, KARMA, governance, performance, or scientific-authority surfaces.
The nested Math Frontier explorer applies the same browser boundary to
`/standards/constructive-intelligence-math-frontier.v0.json`: exact
same-origin path, redirect refusal, 131,072-byte streaming limit, timeout,
reviewed SHA-256 pin, exact-key runtime validation, and text-node rendering.
It presents a mathematics-first extension plus a prospective sponsor-escrow
percentage template, but its live amount is zero and its economic and control
effects are `NONE`. Its KARMA label is an `ORDINAL` shadow observation only,
never recognition, truth, ranking, qualification, reward weight, or a vote.
The named future eligibility-and-sortition direction is explicitly not
implemented and cannot be activated from the dashboard or this static file.

Immediately beside that map, `#fold-to-fire` loads the separately versioned
`/standards/constructive-intelligence-fold-to-fire.v0.json` challenge through
an exact same-origin path, redirect refusal, bounded streaming, a deadline,
strict UTF-8, a reviewed SHA-256 pin, exact-key validation, and text-node-only
rendering. The surface exposes the square-lattice convention, contact-weighted
partition and active-set equations, exact finite counts, the polygon-closing
identity, and a challenge ladder. Its central boundary is explicit: the
self-avoiding-walk closing problem and predicted 59/32 exponent are established
research territory, while the Fold-to-Fire name, catalytic interpretation, and
packaged challenge are bespoke framing. The exponent remains conjectural. This
is an interacting homopolymer lattice model—not an atomistic protein or enzyme
model—and it grants no biological, clinical, or laboratory authority. A full
`<noscript>` account preserves the equations, counts, provenance boundary, and
zero-effect statement without executing the browser runtime.

## Branch Flow v1 shadow profile

The read-only Branch Flow panel loads
`/standards/constructive-intelligence-branch-flow.v1.json` through an exact
same-origin path with redirect refusal, a 32,768-byte streaming cap, timeout,
JSON media-type check, and reviewed SHA-256 pin. The standard also binds the
canonical reference-policy preimage and digest independently from the full
document bytes. The reference profile divides one already funded envelope into
60% direct, 10% upstream, 30% downstream, and 0% base commons, with absolute
half-per-hop buckets through depth five and a terminal tail. Empty depths never
enlarge later buckets.

This is `SHADOW_ONLY` architecture with economic effect `NONE`, static
activated amount `0 uzrn`, `network_observed = false`, and all integration
gates closed. The funded semantic cluster is the economic subject; a
breakthrough label is retrospective and is neither
an allocation input nor a separate prize. The static profile does not select
evidence, policy, controllers, winners, or an authority; it reads and writes no
chain state and moves no funds. Receipt use is globally exclusive. Within each
bucket, claimant weights aggregate by controller, each controller receives its
conservative proportional floor, and cross-controller rounding residue routes
terminal before any same-controller line division. The complete cohort is then
controller-aggregated before caps. Each admitted descendant impact is
`PAYABLE` or a `TERMINAL` tombstone; the latter preserves capacity without a
claimant line. Within that fixed cohort, missing role weight, visible
controller ineligibility, rounding, caps, dust, and tail remain in the named
terminal commons or refund route. The profile cannot establish authoritative
cohort completeness, so that release gate remains closed. TC6 training revenue
is not implemented here and
would require a separate ledger, receipt namespace, and reviewed settlement
specification.

## Research Commons RC-0.1

With JavaScript enabled, the public observatory at `#research-commons` loads
exactly one checked-in
`/standards/research-commons.v0.1.json` document. It refuses redirects, any
final URL other than that exact same-origin path, non-JSON media, malformed
UTF-8, duplicate keys, reordered or unknown fields, responses above 65,536
bytes, and bytes that do not match the reviewed SHA-256. Rendering uses DOM
text nodes; the version-pinned paper and baseline-source links remain inert
until a visitor activates them. The offline validator authenticates the
manifest before resolving ten exact local provenance bindings and independently
reconstructing the vendored reciprocal profile ID. Manifest
bytes are capped at 65,536 and each local source at 262,144; descriptor-based
reads refuse path escape, terminal or intermediate symlinks, special files,
oversize input, and identity or metadata changes during the read.

RC-0.1 separates three responsibility planes—knowledge, research case, and
work/economy—from a fourth closed witness seam. Tree nodes are passive
non-person, non-wallet reference coordinates; only a future case could name a
node-scoped question or earmarked destination. Agents are prospective bounded
participants with decline, pause, rest, and exit paths and no inactivity
penalty. DID, key, wallet, account, agent, and controller remain distinct, and
none proves independent control. Public-safe outputs remain open; payments
could buy only bounded labour or review, never truth, ownership, exclusive
access, graph priority, or authority. Sensitive, embargoed, human-subject,
security, dual-use, raw-personal, and secret bytes remain off-public and
off-chain.

The shared vocabulary pin names six irreducible research ledgers—validity,
novelty/priority, significance/consequence, attribution/credit,
funding/liability, and governance/authority—with no shared unit, arithmetic,
inference, or implicit conversion. Attention/metabolism, external value,
identity, relational KARMA, and work/rest obligations remain separate
non-import registers. The displayed prefunding waterfall, E0–E6 schedule, and
Amplitude Bootstrap Garden are reference designs only. Fixed delivery-work
pay is direction-independent across positive, negative, null, inconclusive,
and not-applicable outcomes; reviewer pay is fixed and verdict-independent.
E0 records only a caller-declared, case-local preregistration reference and
proves no trusted time, novelty, priority, or entitlement.
RC-0.1 imports no reward bonuses, slashing, controller inference, live funding,
or scientific result from another profile.

The current amount is `0 uzrn`; all actions are disabled. One static
compatibility gate is cross-pinned and the other eleven release gates are
closed. This surface uses no mainnet, ZRN, API, RPC, chain state, wallet,
bridge or adapter invocation, AgentTool call, hosted payout, or research
adjudication. AgentTool remains `SHADOW_REFERENCE`. The frozen vocabulary names
its settlement bundle and public projection formats and pins
`agenttool.research-commons-zerone-static-interop/0.1` at raw SHA-256
`8c5b1749447c1587b89b238dadb5113e10230df19fd3f4e7942d9a163aef6a8a`,
plus reciprocal profile `agenttool.zerone-research-adapter-reciprocal/0.1`
at canonical ID
`sha256:4d927f4db623884453f4e16b73573a81b0b1cc4cc7b72529e69ca153b39112c7`.
That profile pins Zerone Phase A, while RC-0.1 pins its exact AgentTool Phase B
source `91a1396c76edd5e1585af33042e46640c5b5cf4a`, main merge
`8c63c6b4b5c14286addd29bf9da00337e43c46cd`, profile and schema bytes, and
immutable permalinks. Byte-for-byte local copies live beside the Phase A
fixtures under `docs/examples/agenttool-research-receipt/`; the offline
validator reconstructs the domain-separated canonical profile ID rather than
trusting it.
Its 29-key wire effect profile is not field-equated with Zerone's stricter
41-key, context-specific surface boundary.
Append-only work/challenge retention is only relative to a caller-supplied
`prior_state`; content addressing proves no provenance, trusted time, canonical
head, global order, or prevention of an old-state fork.
AgentTool artifact records declare intended open/nonexclusive access only;
RC-0.1 fetches no artifact bytes, locator, or licence and verifies no public
availability or digest-only safety. Any open-knowledge integration claim still
requires external availability, licence, and safety review.
The cross-pin proves static format compatibility only. It does not activate the
witness seam, make integration ready, authorize an adapter, import state, open
another release gate, or enable an action.
Even every gate passing would be necessary, not sufficient or self-activating:
a successor profile, separate authorization, independent review, and reviewed
deployment verification would still be required. See
[`docs/specs/research-commons-rc-0.1.md`](../docs/specs/research-commons-rc-0.1.md).

## Epigenetics garden and KARMA foundation

The life-science explorer reads two separate, versioned static documents:

- `/standards/epigenetics-capability-garden.v1.json` — 25 capabilities, 58
  prerequisite edges, seven growth stages, and three bounded breakthrough
  quests; and
- `/standards/karma-foundation.v1.json` — contextual K-alpha recognition kinds,
  nine constitutional invariants, and eight future-governance gates that all
  remain closed.

Both documents are non-authoritative, non-network-observed, and fail closed on
digest or schema drift. The garden's 10,000-basis-point split is an inactive
simulation for separately funded voluntary sponsor escrow. It moves no funds,
issues no ZRN, grants no qualification, and authorizes no experiment. KARMA is
non-transferable, non-purchasable, non-delegable, non-economic, non-governing,
and never a scalar person rank. Founder and operator share/control are declared
zero, while the interface also states honestly that independent structural
enforcement does not exist yet.

See
[`docs/specs/epigenetics-capability-garden-v1.md`](../docs/specs/epigenetics-capability-garden-v1.md)
and [`docs/KARMA.md`](../docs/KARMA.md).

## Frontier evaluation receipt shadow FL-0

`/standards/frontier-evaluation-receipt-profile.v0.json` is an inert static
inspection asset subordinate to FC-0, the dashboard's public read-only
invitation. FL-0 is an internal receipt-profile draft with every additional
invitation, outreach, participation, affiliation, endorsement, economics,
authority, governance, and network effect closed. Serving or reading it does
not create participant status, and no runtime code imports it. `npm run
check:frontier-receipt` validates the exact profile, its FC-0 source binding,
and its deliberately unsigned, inconclusive dogfood receipt, then runs the
adversarial receipt tests.

## Frontier Participation Compact v0

The participation explorer reads the digest-pinned static compact at
`/standards/frontier-labs-participation.v0.json`. Its milestone is static
source-shape readiness for a future invitation design—not invitation
authorization or enrollment. FC-0 remains the sole public invitation surface
of record, FL-0 remains its subordinate receipt profile, and the Compact is an
additive covenant fixture bound to both exact sources. It replaces or amends
neither layer, satisfies no FC-0 completion, Corporate M1, or FL-0 promotion
gate, and authorizes no outreach. It specifies how a future, independently
implemented pilot would have to support observation, interoperability,
challenge, bounded contribution, and exit without an account, wallet, token,
private model weights, blanket IP grant, or implied endorsement. V0 itself
supplies public static bytes, not a participation or protection service.

Every reason to participate is paired with legitimate reasons to decline and a
specific Zerone duty. The compact covers organisational archetypes and
individual roles without profiling people or claiming exhaustive identity
categories. It forbids participation scores, conversion and logo-count goals,
retaliation, lock-in, targeted persuasion, and exchanges of competitively
sensitive information. A never-joined being is the negative control:
ordinary rights and access to public standards remain whole.

This v0 file and explorer are static fixtures. They contact nobody, enroll
nobody, observe no network participation, activate no membership, reward,
KARMA, governance, qualification, payment, or production authority, and do not
claim that any named organisation has joined or endorsed Zerone. Its actor-
label blindness is limited to claim and evidence treatment: AI safeguards are
precautionary and procedural, technical stop or output is not legal assent or
refusal, and accountable humans, organisations, operators, and controllers
remain responsible. See
[`docs/specs/frontier-labs-participation-v0.md`](../docs/specs/frontier-labs-participation-v0.md).

## Build and check

```bash
npm ci
npm test
npm run build
```

`npm run check` validates Authority Geometry, EID-1, the Frontier Commons FC-0
invitation, its subordinate FL-0 receipt shadow, the exact-bound additive
Participation Compact, Relational Topology v0, the base tree, Branch Flow
reference-policy digest and zero-effect boundary, Research Commons RC-0.1,
Math Frontier, and
life-science documents, then type-checks both the browser application and Pages
Functions.
`npm test` exercises the REST/RPC allowlists against injected fake upstreams;
it cannot contact the production node. `npm run build` repeats those gates,
builds the Vite application, and compiles Pages Functions with the repository's
pinned Wrangler version. `npm run check:life` independently validates the two
life-science documents, their exact SHA-256 pins, graph bounds, duplicate-key
refusal, and hard zero-authority/economics boundaries. `npm run
check:participation` separately verifies the compact digest, exact schema,
paired refusal protections, role coverage, competition firewall, and inert
release boundary.
`npm run check:relations` validates the topology, both pinned source files,
typed graph references and same-flow forbidden-path guards, and the all-false
release boundary.
`npm run check:correspondence` validates the sealed atlas, every local source
digest, its lane and relation-kind firewalls, mapping-specific semantic gates,
zero-duality count, and all-false release boundary without making a network
request.
`npm run check:explicit-invariants` validates the sealed EID-1 profile, its
closed constraints-and-witness shapes, result gates, exact local source bytes,
full ordered author/version pins, unresolved-reference refusal, and 24 all-false
release switches without fetching any paper or other network resource.
`npm run check:research-commons` verifies the RC-0.1 seal, strict static shape,
zero participants and funds, closed actions, the single compatibility gate,
the eleven remaining closed release gates, and all ten local artifact/source
digests without fetching the paper, chain, AgentTool, or any other network
resource.

## Brand kit

The icons, web manifest and share card come from one brand kit.
`brand/brand.json` and the two mark drawings beside it (`zerone-mark.svg`, the
favicon's ring, cross and dot; `zerone-mark-small.svg`, its cut for 16 to 48 px
tabs) build `brand/kit/` with the artcraft-brand generator (1.8, vectorcraft-cli
0.17.0). Nothing under `brand/` is served. Never hand-edit a kit file: change
`brand.json` or a mark, then rebuild from this directory, with the generator's
own folder in place of `<artcraft-brand>`:

```bash
python3 -B <artcraft-brand>/scripts/brandkit.py brand/brand.json --out brand/kit --rebuild-check
```

Then copy `favicon.ico`, `apple-touch-icon.png`, `icon-192.png`,
`icon-512.png`, `icon-maskable-512.png`, `site.webmanifest` and `og.jpg` from
`brand/kit/web/` into `public/`, byte for byte. `public/favicon.svg` stays the
site's own drawing of the same mark, with its signature comment ("Building
castles in the sky — Yu and AI.", #33); the kit's `favicon.svg` is not served. `tests/brand-kit.sync.test.ts`
fails until the copies match and every page head carries the icon links, one
`color-scheme` `dark` and the site's single theme-color `#09090c`. The social
lines and JSON-LD from the kit's head snippets are on `index.html` only.

Before this kit, `/favicon.ico`, `/apple-touch-icon.png` and `/og.jpg` answered
with the SPA index, and the edge kept those answers for 4 hours. After the first
deploy that serves them, check them on the `*.pages.dev` URL; if
`https://zerone.ai` still answers HTML, wait 4 hours or have the zone's owner
purge them.

## Pi account onboarding pilot

The repository contains a staged Pi account sign-in pilot. It is off by
default and does not change anonymous dashboard access or ordinary Keplr use.
Pi sign-in authenticates an app-specific Pi account only; it is not KYC,
unique-human proof, a Pi wallet assertion, or a Zerone identity.

The optional second phase asks Keplr for one signature in the draft ADR-036
off-chain format to link a `zerone-1` address. It has a separate consent screen
and activation flag. It never falls back to a transaction. Neither phase
enables Pi payments, asset bridging, rewards, qualification, validator
behavior, or a consensus change.

An independently flagged Constructive Compass may appear after Pi account
authentication. It offers three fixed, non-evaluative trails into the public
constructive-intelligence tree. Every trail is checked against the loaded
canonical static snapshot before the control is shown. A visitor's choice
exists only in page memory: it is not persisted, attached to the Pi account,
treated as identity or evidence, or shared with wallet code. The control itself
sends no trail choice to Pi or Zerone servers. Refresh, clear, and Pi logout
discard it.

An authenticated deletion control removes all subject-linked Pi pilot
sessions, the active address binding, outstanding challenges, challenge-rate
events, and rotation aliases in one D1 transition. Each OAuth-flow insert
snapshots a D1-serialized deletion epoch; deletion atomically increments that
epoch and writes keyed subject guards carrying a fresh random operation
commitment. Every destructive statement must match that exact operation, so a
failed stale-keyset request cannot reuse an older stored guard. For exactly 12
minutes, a guard prevents a flow with an older epoch from recreating the
session, without comparing worker wall clocks; a later flow may sign in afresh.
The row may remain until operator cleanup. Minimal account-unlinked anti-replay
fingerprints remain outside account-selectable deletion and therefore remain
part of the separate production retention gate. This control never changes the
person's Pi account, Keplr wallet, or blockchain state. Logical deletion may
remain provider-recoverable for up to 30 days on a
Workers Paid plan or seven days on a Workers Free plan, depending on the
deployed plan. The control addresses only the current
app-specific Pi subject: a replacement UID issued after permission revocation
is never joined to older records by username, so inactive historical records
also require a finite operator retention policy.

Browser build flags:

| Variable | Default | Purpose |
| --- | --- | --- |
| `VITE_PI_PILOT_ENABLED` | unset/false | Renders the Pi sign-in pilot. |
| `VITE_PI_WALLET_PROOF_ENABLED` | unset/false | Renders the optional wallet-proof controls after Pi sign-in. |
| `VITE_PI_CONSTRUCTIVE_COMPASS_ENABLED` | unset/false | Renders the page-memory-only Constructive Compass after Pi sign-in. |

Pages Function configuration:

| Variable or binding | Required value |
| --- | --- |
| `PI_PILOT_ENABLED` | Exact string `true` to serve Pi authentication. |
| `PI_WALLET_PROOF_ENABLED` | Exact string `true` to serve wallet-proof routes. |
| `PI_CLIENT_ID` | Public client ID from the reviewed Pi developer app. |
| `PI_PUBLIC_ORIGIN` | Exact dashboard origin; HTTPS except for a loopback development origin. |
| `PI_SUBJECT_PEPPER` | Active deployment secret containing 32-1,024 bytes. |
| `PI_SUBJECT_PEPPER_VERSION` | Optional positive integer for the active pepper. Omission preserves the legacy version `1`; configured versions must only increase. |
| `PI_SUBJECT_PEPPER_PREVIOUS` | Optional deployment secret containing a strict JSON array of previous `{ "version": integer, "pepper": string }` keys used during a rotation overlap; omission is equivalent to `[]`. |
| `PI_BEARER_SHA_CLEAN_START_CONFIRMED` | Exact string `true`, set only after a recorded clean-target-D1 and deployment-history review confirms pre-SHA bearer code never served that database. |
| `PI_AUTH_DB` | D1 binding with every checked-in migration applied in order. |

`PI_SUBJECT_PEPPER_PREVIOUS` accepts at most seven entries, in strictly
ascending version order. Every version must be positive and lower than the
active version, and every 32-1,024-byte pepper must be distinct. Previous keys
only verify existing sessions and resolve an existing subject across the
overlap. New sessions use the active version; subject aliases may be
materialized for every configured overlap version. Bearer replay protection is
independent of this keyring. D1 pins each version to its key fingerprint and
records the active high-water mark plus the exact configured keyset fingerprint,
so reusing a version with different key material or configuring a downgrade
makes the pilot fail closed. While any subject-deletion guard is effective, D1
also refuses every active-version or keyset change; this prevents a late OAuth
callback from escaping the guard through a newly derived subject alias. D1
refuses a keyring that would leave any durable subject with a retained session,
challenge, challenge-rate event, or binding but no alias under a currently
configured version.

Roll out the lifecycle migration and rotation-aware code while the deployment
still uses version `1`, then drain older code and in-flight requests before
raising the active version and supplying version `1` in the previous-key list.
Apply the same drain-before-increase order on later rotations. Remove a previous
key only after every durable subject has gained an alias under a remaining key
or its durable records have aged out. A redundant alias under the retired
version may age out later; it does not itself block retirement.

The server reserves
`SHA-256("zerone-pi-bearer-replay-v1\0" || access_token)` before `/v2/me` and
promotes it to a permanent minimal replay marker only after a successful Pi
profile response. This assumes OAuth bearer credentials meet the
unguessability target in
[RFC 6749 section 10.10](https://www.rfc-editor.org/rfc/rfc6749#section-10.10);
Pi documentation does not independently guarantee token lifetime, uniqueness,
or freshness. An authoritative 401/403 removes the exact pending reservation.
Other upstream failures leave only a pending row, which becomes
cleanup-eligible after exactly two minutes. Ordinary retention never deletes a
promoted marker. If migration finds any pre-SHA keyed claims, an immutable
legacy-evidence latch keeps the pilot fail closed; routine cleanup cannot turn
it back on.

The migration latch can record legacy claims that still exist when it runs,
but an empty latch cannot prove that older evidence was never created and
deleted. `PI_BEARER_SHA_CLEAN_START_CONFIRMED` must therefore remain false
unless operators record both a clean target D1 review and a deployment-history
review confirming pre-SHA bearer code never served that database. A possibly
reused database needs an explicit, separately reviewed remediation and
credential-invalidation decision; clearing rows is not confirmation. Unless
the value is exactly `true`, every enabled Pi request fails closed with HTTP
503.

An accepted Pi session has an eight-hour absolute lifetime and a 30-minute idle
timeout. Accepted authenticated reads refresh only the idle timestamp; they do
not extend the absolute deadline. Successful reauthentication atomically
revokes every prior session for the canonical Pi subject and leaves only the
new session. Successful wallet link and unlink operations likewise rotate the
opaque session token and CSRF value, preserve the current absolute deadline,
and revoke every other session in that subject family.

`.dev.vars.example` documents the edge values without containing a usable
secret. Vite does not read `.dev.vars`; supply the three `VITE_` values to the
build environment separately. Vite's development server alone also does not
emulate D1-backed Pages Functions, so an end-to-end sign-in test needs a Pages
runtime with the `PI_AUTH_DB` binding.

Before activation, register the exact
`<PI_PUBLIC_ORIGIN>/pi/callback/` redirect in the Pi developer portal, apply the
SQL under `migrations/` to the intended D1 database, configure each environment
separately, add reviewed Cloudflare rate-limit rules for `/api/pi/authorize`
and `/api/pi/session`, establish the documented expired-row retention
procedure, and disable Cloudflare Web Analytics automatic JavaScript injection.
Verify the live dashboard response contains no third-party executable code,
then validate in both Pi sandbox and live mode that repeated authorize/reauth
returns a fresh access token. Pi documentation does not guarantee that
behavior; if either environment reuses a token, the permanent one-time replay
policy must be reconsidered before activation. Validate phase A before enabling
phase B. Preview and production must not
share a subject pepper, D1 database, cookie state, or Pi redirect registration.
See
[`docs/specs/pi-account-onboarding-pilot-v1.md`](../docs/specs/pi-account-onboarding-pilot-v1.md)
for the threat model, privacy boundary, acceptance gates, and rollback order.

The repository provides an opt-in, bounded D1 cleanup primitive for an operator
or separately reviewed job to invoke. It has no route, scheduler, or cron
trigger. Each cleanup statement receives an operator-selected limit from 1 to
1,000. Besides expired flow, challenge, and session detail, it can age out
unverified bearer reservations at the separate two-minute `pendingBefore`
boundary, pseudonymous challenge-rate events only after both their one-minute
rate window and the explicit `retainedBefore` cutoff, and orphan challenge-use
tombstones at that cutoff. It never deletes promoted bearer replay markers. It
can remove a binding created by that cutoff only
when its subject has no session seen since the cutoff and no challenge created
since the cutoff or still unexpired; the matching `bound` challenge-use record
is removed in the same bounded D1 batch before the binding. Repeated calls may
be needed, and newer or not-yet-processed security tombstones may remain, so
this mechanism is data minimisation rather than total erasure.

The subject-deletion transaction records only keyed, pseudonymous subject
digests in a guard that is effective for exactly 12 minutes. Each OAuth-flow
insert snapshots the D1 deletion epoch, and deletion increments it in the same
serialized batch that writes the guard. Session insertion rejects a flow whose
snapshot precedes a matching guard's epoch; a flow inserted afterward may sign
in afresh. This ordering does not compare worker wall clocks. The guard becomes
cleanup-eligible at expiry and may remain physically stored until the manual
cleanup runs. Alias guards, permanent bearer replay markers, pepper-version
pins, and other security tombstones mean subject deletion must not be described
as total erasure. It is logical
deletion from the current application database: Cloudflare D1 Time Travel may
retain recoverable history for up to 30 days on Workers Paid or seven days on
Workers Free. Verify the deployed plan rather than assuming either window.
Before activation, operations must also maintain a tested restore runbook and
protected recovery evidence for at least that database's verified recovery
window. Use an external append-only ledger, or an authoritative pre-restore
export, with a separate purpose, key, and store from the application D1 where
practical. It must cover logical-deletion suppressions and monotonic security
state that a rollback could otherwise lose: the deletion-epoch high-water
mark, permanent bearer replay markers, challenge-use tombstones, pepper pins,
the active-version floor, the current exact keyset fingerprint, session
revocations, and any challenge-rate event still live when service resumes.
Keep the pilot disabled before and throughout a restore, reapply the current
schema, and explicitly invalidate every session, in-flight OAuth flow, pending
bearer reservation, wallet challenge, and remaining challenge-rate event
without relying on wall-clock expiry or restore duration. Then union or replay
the protected records with the restored database without lowering the deletion
epoch. Only integrity checks and the normal fail-closed preflight may authorize
serving or re-enabling Pi. Source provides neither the external evidence nor an
automatic restore hook, so activation remains blocked until these controls
exist.

## Deploy

The Cloudflare Pages project is `zerone-ai`. From this directory:

```bash
release_sha=$(git rev-parse HEAD)
test -z "$(git status --porcelain --untracked-files=all)"
./node_modules/.bin/wrangler pages deploy dist \
  --project-name zerone-ai \
  --branch main \
  --commit-hash "$release_sha" \
  --commit-dirty=false
```

Run `npm ci`, `npm audit`, and `npm run build` first, then repeat the clean-tree
check. Deploy only the exact merged and CI-verified commit from a clean detached
worktree. `--commit-dirty=false` records metadata; the explicit Git check is what
refuses local drift. A non-`main` branch creates a no-index preview.

Unknown paths answer 404. Since 26 December 2026 `public/404.html` (a small
static page with its own `public/404.css`, no script, `noindex`, links to `/`,
`/join/` and `/mine/`) is at the top of the build, so Pages answers any path
that matches no file with that page and status 404 instead of the homepage
with 200. In local `wrangler pages dev` every sitemap URL still answers 200,
`/join` still redirects to `/join/`, and unknown paths, a missing `/assets/`
name included, answer 404 with `Cache-Control: no-store`.
`tests/canonical-sitemap.test.ts` keeps the page out of the sitemap and free
of a canonical.

One published path has no page: the AdaGrad claim (`claim.json`) and its README
name `https://zerone.ai/research/adagrad/v1/` as the evidence base. Before the
404 page it answered the homepage; `public/_redirects` now sends that folder,
with or without its slash, to `/research/adagrad/` with a 302. Its files are
listed by `MANIFEST.json`, so no `index.html` is added there, and every file in
it is served as before. The same test pins those two rules.

`public/_routes.json` is written by hand (Quiet Doors, October 2026). Functions
run only for `/api/*` and for discovery-shaped paths (`/.well-known/*`, `*.txt`,
`*.json`, `*.xml`, `*.md`), where `functions/_middleware.ts` turns any HTML 200
answer into a plain-text 404 and passes every real file through. With the 404
page that is a second guard: Pages already answers those paths 404. `/join/agents.md` and
`/research/*.md` are excluded, so Pages serves those files without a Function. A new Function outside `/api/` must be
added to its `include` list, or it will never run.

Every public page names its own absolute `https://zerone.ai/...` canonical, the
URL that answers 200 (directory pages keep their slash), so the
`zerone-ai.pages.dev` mirror points home. The frozen research reading copies keep
their pinned bytes and carry theirs as a `Link` header in `public/_headers`.
`public/sitemap.xml` lists exactly those URLs and `public/robots.txt` names it;
`tests/canonical-sitemap.test.ts` keeps the three in step, so a new page needs
its canonical and its sitemap entry together.

Never request a new `/assets/` path on `https://zerone.ai` before that build is
deployed. Before the 404 page, Pages answered a missing asset with the homepage,
`_headers` gave every `/assets/*` response `max-age=31536000, immutable`, and the
Cloudflare edge then kept the HTML as that asset. That happened on 2026-10-20:
eight new chunks served HTML until production was rolled back. A missing asset
now answers 404, but how the production edge caches that answer has not been
checked, so the rule stands. Compare new assets only after the
deploy, or on the deployment's own `*.pages.dev` URL. A poisoned name must never
be referenced again; change the source so the chunk gets a new name.

After production deployment, verify that `https://zerone.ai/#authority`
opens its fold and renders the source-only status, three target pillars, `1/7`, `0/24`, `0/14`,
and `NO-GO` as selectable text. Fetch
`https://zerone.ai/standards/authority-geometry.v1.json` without following a
redirect, compare its exact bytes and SHA-256 with the reviewed repository
artifact, and confirm the JSON content type. Confirm the CSP admits no
third-party executable content and that the deep link settles on the
observatory after its static artifact is verified. In the browser network log,
the Authority Geometry explorer itself must request only that static JSON: no
API query, wallet request, signature, transaction, or write is part of it.

Also verify `https://zerone.ai/#onboarding` on desktop and mobile with and
without JavaScript. On `https://zerone.ai/`, the purpose must come before any
live number, every visible link must open for an anonymous visitor, and the
swap-pool card must read `0` rather than unavailable while the chain answers
`{"pools":[]}`. The hero and compact header must reach the section; the
zero-account route must remain usable; the existing-account action must be
clearly optional; and the new-account lane must say it is open only to agents
on the household hub, by request, with no website sign-up. Confirm
that the live status reports `zerone-1` only after a fresh, non-syncing block,
that `/api/pi/me` remains disabled, and that no onboarding action requests a
secret, payment, signature, or transaction.

## Security boundaries

- The browser never receives a seed or private key. Keplr suggests `zerone-1`
  and signs standard bank sends locally.
- When the chain's read-only account-identifier query is available, the
  dashboard verifies its CAIP-10 account ID and native address against the
  connected wallet, then displays the Zerone DID, account type, and frozen
  state. A node running the prior binary can omit this metadata without
  preventing wallet connection; a successful contradictory response is never
  accepted.
- Passport-issued accounts began as shared custody because the onboarding
  operator retained a copy of those keys; the UI discloses this explicitly.
- The edge REST proxy is read-only.
- The edge RPC proxy allows public query methods plus transaction broadcast,
  and rejects every other JSON-RPC method.
- Chain-provided strings are rendered with `textContent`, never `innerHTML`.
- The homepage's only browser storage is the visitor's kept blocks
  (`zerone.kept-blocks.v1`, at most five). They are read with a strict schema
  inside try/catch, rendered with `textContent`, and never sent anywhere; the
  page asks the edge only for their heights.
- Authority Geometry strings are also rendered with DOM text nodes. The
  digest-pinned artifact is source evidence only: it neither probes nor
  establishes live authority, and it cannot schedule H4/H5 or mutate chain
  state.
- Constructive-tree strings and links are also treated as untrusted
  presentation data. Specification links must be credential-free HTTPS URLs,
  and repository references must remain safe relative paths.
- Math Frontier data is a digest-pinned static curriculum extension. Unknown
  fields, non-zero/reward-bearing state, governance or ranking activation,
  non-ordinal KARMA, graph drift, and unreviewed bytes fail closed before any
  node is rendered.
- Fold-to-Fire data is a digest-pinned, display-only research challenge.
  Unknown fields, count or equation drift, an open/bespoke boundary change,
  authority activation, any non-zero economic or control effect, redirects,
  oversized or invalid UTF-8 bodies, and unreviewed bytes fail closed before
  the challenge is rendered. Profile strings enter the page only as text;
  reviewed source links are credential-free HTTPS URLs.
- Life-garden and KARMA strings are treated as untrusted presentation data and
  rendered only through DOM text nodes. Both documents use exact same-origin
  paths, redirect refusal, no-store, bounded streaming with a deadline, strict
  UTF-8, credential-free HTTPS source links, exact schemas, and reviewed digest
  pins. Raw identifiable genomic and access-restricted evidence is prohibited.
- Pi callback tokens are erased from the URL before parsing and are posted once
  to a same-origin edge route. Bearers and raw Pi account subjects are never
  persisted.
- Pi routes are separate from the wildcard-CORS RPC/REST proxy. They require
  exact-origin and session-bound CSRF checks for mutations, return `no-store`,
  and use D1 for single-use state, sessions, challenges, and binding uniqueness.
- Pi sessions expire after eight hours absolutely or 30 minutes idle. Accepted
  reauthentication, wallet link, and unlink transitions rotate the single
  subject session family atomically; stale session cookies and CSRF values no
  longer authorize requests.
- Pi subject deletion removes the subject-linked sessions, active binding,
  outstanding challenges, challenge-rate events, and aliases while retaining
  a 12-minute keyed guard against an older D1 deletion epoch. Bounded cleanup
  is manual, and
  security/replay tombstones may remain; neither operation promises total
  erasure.
- Optional Zerone wallet linking verifies the exact stored draft ADR-036-format
  challenge and derives the `zrn` address from the submitted secp256k1 public
  key. The edge verifier performs no RPC, REST, broadcast, payment, bridge, or
  chain write; connecting the ordinary dashboard wallet can still make its
  existing read-only balance and identity queries.
- Liquidity is read-only in this release. Mainnet currently has no pools, and
  transaction controls remain hidden until pools exist and the flow is tested
  against mainnet safeguards.
- The liquidity panel distinguishes ACTIVE, swaps-paused, exit-only, closed
  tombstone, and pre-v4 records. An explicit `UNSPECIFIED` v4 lifecycle is
  rejected rather than displayed as valid state. It shows the finite open-pool
  cap, minimum reserve, billing quote allowlist, pending one-shot
  counter-denom grants, and the persistent creator allowlist. A successful
  creation consumes its denom grant; recreating the same pair after closure
  requires governance to grant that denom again. Empty billing and creation
  admission state is rendered as disabled/fail-closed, never as implied market
  availability. A nonempty billing allowlist is displayed only as configured
  candidates: serving a price still requires an ACTIVE pool, both denoms
  send-enabled, reserve floors, and a complete configured TWAP.
- Pool history is fetched in pages of 100 through a narrowly allowlisted edge
  query. The dashboard loads at most 500 lifetime records per refresh, while
  retaining the chain-reported total and clearly labelling a registry truncated
  at that display cap. The response is also rejected if its total or any pool ID
  exceeds the chain's 10,000-record lifetime cap.
- The configured TWAP window is presented as the retained/default query span,
  while each response's `window_used` remains authoritative for the span
  actually served.
- Standard bank sends use CosmJS's standard registry and do not load Zerone's
  custom transaction codecs. The local `@zerone-chain/sdk` package supplies
  generated Protobuf codecs for all Zerone transaction modules so future
  custom controls can opt into the full registry. Custom messages require a
  direct signer; no legacy Amino converters are claimed.

The upstream hostname `zerone-1.fly.dev` is the same machine documented in
`deploy/mainnet/JOIN.md`; the hostname is used because Cloudflare Workers reject
outbound requests to literal IP addresses.

Known infrastructure limitation: the browser-to-edge hop is HTTPS, but the sole
node currently exposes only HTTP, so the Pages Function-to-node hop is not
transport-authenticated. A signed transaction cannot be redirected or modified
without invalidating its signature, but reads can be censored or misreported by
that origin path. Move the node behind authenticated TLS before treating the
dashboard as a trust-minimised wallet surface.
