# gvgw

> *Generic Virtual Gateway — a thin, identity-aware, HTTPS-shaped tunnel that connects everything.* Part of the [suhrut](https://github.com/suhrut) project family.

**Status: very early. Walking skeleton in progress.**

gvgw is a self-hosted tunnel that bridges laptops, k8s clusters, IoT devices, and home networks to remote services over a single QUIC-based HTTPS channel on port 443. It is opinionatedly transport-only: identity and policy at the edges, opaque bytes in the middle, no protocol intelligence about what's tunneled.

## What's different

- **HTTPS-port-443 indistinguishable.** QUIC on UDP/443 with a TLS cover server on TCP/443. Looks like a normal HTTPS server to scanners and DPI. Self-hosted alternatives today (WireGuard-based, custom-protocol) are all fingerprintable on the wire.
- **Heterogeneous endpoints in one overlay.** Same identity model for laptops, k8s pods, ESP8266 IoT devices, home appliances, and cars. Existing tools target one or the other; none target both with a unified policy layer.
- **Thin tunnel, fat governance.** gvgw is opinionatedly transport-only. Inner protocol bytes (SSH, postgres, MQTT, HTTP) stay opaque. Identity (mTLS + API key + ACL) lives at the edges. Audit is the cryptographically-attributed substrate everything is recorded against.
- **Outbound-only proxy deployment.** Proxies open one QUIC connection out to the server; no inbound ports, works behind any NAT or restrictive firewall. TR-069-style control via persistent bidirectional stream.
- **Cloud-provider neutral governance.** Uniform ACL across AWS, Azure, GCP, on-prem, home networks, and IoT fleets. Not a CSP-specific tool.

## Status

| Feature | Status |
|---|---|
| Wire protocol spec (HTTP/3 + CONNECT) | 🚧 in progress |
| QUIC transport + mTLS | ⏳ planned |
| API key auth + postgres ACL | ⏳ planned |
| SSH tunneling (v1.0) | ⏳ planned |
| Persistent control stream | ⏳ planned |
| Device commissioning via LM | ⏳ planned |
| TCP services (postgres, mysql) v1.1 | ⏳ planned |
| UDP tunneling (CONNECT-UDP) v1.1 | ⏳ planned |
| WireGuard via CONNECT-IP v1.2 | ⏳ planned |
| Overlay network with address allocation v2 | ⏳ planned |
| K8s SA token auth + multi-CA trust | ⏳ planned |

## Quick example

[Walking-skeleton stage — runnable examples land in `demo/` once the substrate is testable.]

## Architecture

gvgw consists of two binaries sharing most of their code:

- **`gvgwd`** — the central server. Accepts connections from proxies, enforces ACL, forwards tunneled traffic to targets.
- **`gvgw-proxyd`** — runs on user devices, LAN bridges, or in k8s. Opens persistent outbound QUIC connection to `gvgwd`, accepts local clients, tunnels traffic through.

Plus an admin CLI:

- **`gvgwctl`** — administers users, devices, API keys, ACL rules, audit logs.

### Identity model

- **mTLS** authenticates the channel (device or local master).
- **API key** carries scope and is rotatable independently.
- **Multiple trust anchors** supported (gvgw's own CA, k8s cluster CAs, SPIRE, enterprise CAs) — added incrementally through v1.3.
- **Application-level identity** (SSH key, app password, etc.) is the endpoint's responsibility — gvgw doesn't see or care.

See [docs/design/](docs/design/) for the full architecture and [docs/protocol/v1.md](docs/protocol/v1.md) for the wire protocol.

## Build & run

[Skeleton stage — Makefile in place, binaries land soon.]

```
make help       # show available targets
make test       # run tests
make lint       # static analysis (vet + staticcheck)
make build      # build all binaries
make all        # lint + test + build
```

## Project layout

```
cmd/             # binary main packages (gvgwd, gvgw-proxyd, gvgwctl)
internal/        # private packages — protocol, transport, auth, storage, ...
makefiles/       # subsystem makefiles included from root Makefile
deploy/          # k3s manifests, docker-compose, systemd units
docs/            # design docs, protocol spec, ops guides
demo/            # walkable end-to-end demonstrations
examples/        # sample configs
```

## Roadmap

- **v1.0** — SSH tunneling, mTLS+API key auth, postgres ACL, persistent control stream
- **v1.1** — General TCP (postgres, mysql, MQTT) + UDP via CONNECT-UDP
- **v1.2** — WireGuard transport via CONNECT-IP
- **v1.3** — Multi-CA trust anchors for k8s/SPIRE/enterprise integration
- **v2.0** — Overlay network: address allocation, naming, peer-to-peer routing

See [V1_0_NOTES.md](V1_0_NOTES.md) for current development progress and decisions.

## Contributing

Early-stage project. The wire protocol and architecture are still settling; major contributions should start with a discussion issue rather than a surprise PR. Smaller fixes, documentation improvements, and design feedback are welcome.

By contributing, you agree your contributions are licensed under the Apache License 2.0 (see [LICENSE](LICENSE)).

## License

[Apache License 2.0](LICENSE).

## About the name

**suhṛt** (सुहृत्) appears in the Vishnu Sahasranama as one of the names of Vishnu — meaning "benevolent friend" or "friend of all beings." The **GV** prefix carries forward the memory of Gorti Viswanadham. The project name is its own quiet practice.
