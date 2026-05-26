# V1.0 Development Notes

> Living journal of v1.0 development decisions and progress.

## Scope

v1.0 ships:

- SSH tunneling end-to-end (SSH client → `gvgw-proxyd` → `gvgwd` → target SSH server)
- mTLS + API key auth between `gvgwd` and `gvgw-proxyd`
- Per-user proxy daemon model (each user runs their own proxy on shared machines)
- HTTP/3 over QUIC on UDP/443 as the wire transport
- TCP fallback on TCP/443 with TLS cover server (for QUIC-blocked networks)
- Postgres for source-of-truth state (users, devices, API keys, ACL, audit)
- Bare-JSON dispatch on a single admin endpoint (extensible via map-in/map-out)
- Persistent bidirectional control stream between proxy and server (TR-069 style)
- Graceful revocation as default; emergency revocation via explicit flag
- ECC keypair per device for IoT bootstrap (commissioning via Local Master)

v1.0 does **not** ship (planned for later):

- TCP services beyond SSH — postgres, mysql, MQTT, etc. (v1.1)
- UDP tunneling via CONNECT-UDP (v1.1)
- WireGuard transport via CONNECT-IP (v1.2)
- Multi-CA trust anchors for k8s integration (v1.3)
- Pluggable auth providers — k8s SA tokens, OIDC, SPIFFE (v2)
- Overlay network with address allocation (v2)

## Key architectural decisions

### Language and transport

- **Go** for both `gvgwd` and `gvgw-proxyd`. Faster development velocity than Rust for v1 horizon. v2 may reconsider for routing fast path.
- **quic-go** for HTTP/3 and QUIC primitives. Production-ready, well-maintained.
- **Standard HTTP/3 CONNECT** for tunneling (RFC 9114). Maximum HTTPS indistinguishability.
- **ALPN: `h3`** — blend into normal HTTP/3 traffic class.

### Identity layering

- **mTLS** authenticates the channel (device or LM identity).
- **API key** carries session scope, rotatable independently of cert.
- Both required in v1.0. Defense in depth: mTLS protects against API key theft; API key protects against cert theft.
- **API key prefix**: `gvgw_<random>` so they're recognizable in greps and logs.
- **Multiple trust anchors** supported by design from v1.0; implementation extends through v1.3.
- **ECC keypair per device** for IoT (Curve25519 default, swappable via algorithm suite byte).
- **Bootstrap-token enrollment** for new principals (users and devices).

### Wire protocol shape

- One QUIC connection per `(proxy, server)` pair.
- Multiple streams on that connection: **one persistent bidi control stream** + **N data streams**.
- Control stream framing: 4-byte length prefix (uint32 BE) + JSON message body.
- Data streams: standard HTTP/3 CONNECT semantics, transparent byte stream after 200 response.
- `Agw-Version` header on CONNECT for protocol version negotiation.
- `Algo-Suite` byte for cipher agility.
- `Agw-Tunnel-Type` for data stream classification (`tcp` only in v1.0).

### Control plane

- **Outbound-only**: proxy initiates all connections; agw never connects to proxy.
- Works behind any NAT, restrictive firewall, corporate proxy.
- **No piggyback** — dedicated control stream gives async push in both directions without overhead on data path.
- **State-sync on reconnect**, not event-sync: server pushes current state (full ACL snapshot, etc.) on reconnect; proxy applies idempotently. Avoids missed-event divergence.

### Audit and logging

- **Application-layer session UUID** (not raw QUIC connection ID) as the join key across all log events.
- **API key hint** = `HMAC-SHA256(deployment_secret, api_key)[-8:]` — never log the key itself.
- Four event streams:
  - `session_events` — connect, disconnect, migrate (long retention for compliance)
  - `operation_events` — per CONNECT or control call (short retention for debugging)
  - `auth_failures` — at least as detailed as successes; catches attacks in progress
  - `admin_events` — privilege exercises on the control plane
- QUIC CID logged separately (not as session ID) for forensic transport analysis.

### Revocation

- **Graceful by default** with bounded grace window (1 hour default, configurable via `Agw-Grace-Until`).
- **Emergency mode (hard cut)** requires explicit `--emergency` flag — for both human admin action and automated systems.
- Automation path: same admin API, service account credential with `revoke:emergency` scope. Throttled (`max_emergency_revokes_per_hour` per service account).
- Audit captures: `revoke_issued at T1`, `revoke_completed at T2`, `revoke_mode: graceful|hard|emergency`.

### IoT device commissioning

- **Local Master (LM)** pattern: phone/laptop with cloud trust commissions new devices over BLE/WiFi/RS232.
- Device firmware ships with **gvgw's public key embedded** as trust anchor (root of trust).
- LM presents an **agw-signed commissioning token** to device during pairing — device verifies signature locally with embedded key.
- Device generates ephemeral keypair; LM relays pub-key to agw; agw returns ECIES-encrypted API key; LM relays to device. **LM never sees the cleartext key.**
- **Multiple embedded pub-keys** in firmware (`current`, `next`, `emergency`) for key rotation without coordinated firmware updates.
- Token format: **COSE_Sign1** (RFC 8152) — CBOR-encoded, designed for constrained devices.

## Forward-compatibility commitments (cheap insurance, baked into v1.0)

These are essentially zero-cost discipline now and pay for themselves entirely the day v1.1/v1.2/v2 work starts:

- `type` field required in `open_tunnel` messages (only `tcp` valid in v1.0; prepares for `udp`, `ip`).
- `protocol` column in postgres ACL schema (only `tcp` rows in v1.0).
- `Tunnel` interface abstraction in code, not `quic.Stream` types threaded everywhere — supports datagram-backed UDP and IP later.
- `tunnel_type` field in audit log schema (currently implicit; making it explicit avoids migration later).
- **Message-type registry on control stream** — unknown types logged and ignored, not errors. Lets v1.1 add `datagram_flow_opened`, v1.2 add `ip_tunnel_established`, etc., without breaking deployed v1.0 proxies.
- Graceful-revocation semantics defined **per-protocol-type** from v1.0 (TCP: connection completes; UDP: N seconds of no activity; IP: handshake re-attempt failure).
- `target_endpoint_id` column in ACL alongside `target_host:port` — enables peer-to-peer authorization in v2 without schema migration.
- **Reserved reverse-tunnel push type** in message-type registry (`open_inbound_tunnel`, status "not yet implemented"). v2 doesn't need a protocol version bump.

## Identity-layer composition with broader vision

gvgw is the **transport substrate**. The TPM-quorum identity layer (separate project family) is the **operation governance**. They compose cleanly:

- gvgw provides cryptographically authenticated, firewall-resistant connectivity.
- Quorum signing layer provides tier-classified policy (routine / standard / sensitive / critical / catastrophic) above gvgw.
- TPM-rooted device certs slot into gvgw's `trust_anchors` table — no protocol changes needed.
- Quorum signature-request messages ride gvgw's existing control stream.

Each layer stays focused: gvgw doesn't try to be smart about identity beyond mTLS+API key; the quorum system doesn't try to be smart about transport. Postgres ACL and audit log are shared substrate.

## Algorithm suite v0

Suite ID `0x01`:

- ECDH key agreement: **Curve25519** (X25519)
- AEAD: **AES-256-GCM**
- KDF: **HKDF-SHA-256**
- Signing: **Ed25519**

ESP8266-compatible via tweetnacl or monocypher (wire-compatible with libsodium's `crypto_box` family).

Reserved for future suites (post-quantum, FIPS-mandated, etc.). Server rejects unknown suite IDs with `unsupported_algo_suite` error.

## Default ports

- **UDP/443** — QUIC (production)
- **TCP/443** — TLS cover server + HTTP/2 CONNECT fallback (production)
- **UDP/8443** — QUIC (development, non-privileged)
- **TCP/8443** — TLS fallback (development)
- **Unix socket** at `~/.gvgw/proxy.sock` (mode 0600) — local IPC on Linux/macOS
- **Named pipe** `\\.\pipe\gvgw-proxy-<user-sid>` — local IPC on Windows

## Open questions still to resolve

- **Binary structure**: three binaries (`gvgwd`, `gvgw-proxyd`, `gvgwctl`) vs single binary with subcommands (`gvgw server|proxy|admin`). Current direction: three binaries (matches gmk's `cmd/<binary>/` per-binary pattern). Revisit if distribution complexity becomes a real problem.
- **ProxyCommand wrapper name**: `gvgw-tunnel <host> <port>` is current direction. Consider whether it should be a subcommand of the main CLI instead.
- **Algorithm suite v0 — confirm before locking**. Current proposal in §"Algorithm suite v0" above. Lock after the protocol spec stub is reviewed.
- **TCP/443 cover-server content**: configurable response page, default to a benign generic page that doesn't reveal it's gvgw.

## Progress log

### 2026-05-26
- Repo created at github.com/suhrut/gvgw, Apache 2.0 license.
- Bootstrap scaffold: LICENSE, README, .gitignore, go.mod, root Makefile + makefiles/{common,build,test,lint}.mk, .github/workflows/ci.yml, docs/protocol/v1.md stub.
- Directory structure aligned with gmk conventions (`cmd/`, `internal/`, `docs/`, `demo/`, `examples/`) plus `deploy/` for gvgw-specific deployment shapes.
- This notes file initialized as the development journal.

[Future entries below as work proceeds.]
