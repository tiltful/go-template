<div align="center">

# go-template

**A production-minded Go starter by [Tilt](https://github.com/tiltful).**

[![CI](https://img.shields.io/github/actions/workflow/status/tiltful/go-template/ci.yml?branch=main&style=flat-square&logo=github&label=CI)](https://github.com/tiltful/go-template/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/codecov/c/github/tiltful/go-template?style=flat-square&logo=codecov&logoColor=white)](https://codecov.io/gh/tiltful/go-template)
[![Go Report Card](https://goreportcard.com/badge/github.com/tiltful/go-template?style=flat-square)](https://goreportcard.com/report/github.com/tiltful/go-template)
[![License](https://img.shields.io/github/license/tiltful/go-template?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.27%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Stars](https://img.shields.io/github/stars/tiltful/go-template?style=flat-square&logo=github)](https://github.com/tiltful/go-template/stargazers)

**Batteries included. Explicit by design. Ready to grow.**

</div>

---

## ✨ Philosophy

A reusable foundation for Go services, APIs, workers and tools. It favors boring, well-supported Go practices over framework-driven architecture:

- **Explicit composition** — Uber Fx wires the application at the edge; business code stays framework-agnostic.
- **Structured observability** — Uber Zap, with production JSON and readable development output.
- **Environment-first configuration** — environment variables override optional YAML, which overrides code defaults.
- **Composable architecture** — start with a small modular application; add HTTP, RPC, storage and messaging only when needed.
- **Operational readiness** — graceful shutdown, health endpoints, container builds, CI, security checks and SBOM.
- **Useful defaults, no ceremony** — interfaces at boundaries, no speculative layers or empty packages.

## 🚀 Included

| Area | Default foundation |
| --- | --- |
| Runtime | Go |
| Dependency injection | [Uber Fx](https://github.com/uber-go/fx) |
| Logging | [Uber Zap](https://github.com/uber-go/zap) |
| Configuration | [Viper](https://github.com/spf13/viper) + [validator](https://github.com/go-playground/validator) |
| REST | [Gin](https://github.com/gin-gonic/gin), backed by `net/http` |
| JSON | `encoding/json` baseline; optional Gin codec build tags |
| Quality | gofumpt, golangci-lint, govulncheck |
| Automation | Task, mise, GitHub Actions |
| Containers | Multi-stage Docker BuildKit, non-root runtime |
| Supply chain | CycloneDX SBOM, dependency updates |
| Releases | GoReleaser, checksums and multi-platform binaries |

The HTTP layer uses Gin for ergonomic routing and middleware while keeping the standard `http.Handler` and `http.Server` interfaces. A standard-library-only HTTP profile remains an option for smaller tools and services. Chi can be added as an alternative router when a thinner, more idiomatic middleware stack is preferred.

Integrations such as PostgreSQL, Redis, Protobuf/Buf, gRPC, Connect, OpenTelemetry, Prometheus, S3 and background jobs belong in optional modules—not in every generated binary by default.

## ⚡ HTTP and JSON performance

Gin is the default REST integration. It is built on `net/http`, so handlers and middleware can interoperate with the standard library. The server is created explicitly with `http.Server` to configure timeouts and graceful shutdown; the application does not use `router.Run()` as its production lifecycle.

Gin supports compile-time JSON codec selection:

| Build tag | Codec | Notes |
| --- | --- | --- |
| *(none)* | `encoding/json` | Compatibility-first baseline |
| `go_json` | [goccy/go-json](https://github.com/goccy/go-json) | Fast pure-Go option; preferred first optimization to benchmark |
| `jsoniter` | [json-iterator](https://github.com/json-iterator/go) | Alternative compatible implementation |
| `sonic` | [Sonic](https://github.com/bytedance/sonic) | SIMD/JIT-oriented option; validate target CPU and architecture |

Use exactly one replacement tag at a time. For example:

```sh
go test -tags=go_json ./...
go build -tags=go_json ./...
```

For Sonic, check Gin's current build-tag documentation and the deployment CPU requirements before enabling it. Codec performance and behavior vary by payload, architecture, and options. The template keeps the standard codec as the predictable default; select a faster codec only after running the project's benchmarks and compatibility tests.

## 🧱 Project layout

```text
.
├── cmd/app/                 # Executable entrypoint
├── internal/app/            # Fx composition root and lifecycle
├── internal/config/         # Typed config, loading and validation
├── internal/httpserver/     # Gin router and net/http server lifecycle
├── configs/                 # Safe example YAML
├── deployments/             # Local development infrastructure
├── docs/
├── scripts/
├── .github/workflows/
├── Dockerfile
├── Taskfile.yml
├── mise.toml
├── go.mod
└── ...
```

The starter intentionally uses a small modular layout. Domain-driven design and stricter Clean Architecture are architectural choices to introduce when the domain justifies them—not mandatory folders in every project.

## ⚡ Getting started

### Prerequisites

- Go 1.27+
- [Task](https://taskfile.dev/)
- [mise](https://mise.jdx.dev/) (recommended)
- Docker (optional)

Install tools:

```sh
mise install
```

Run checks and start the application:

```sh
task setup
task check
task run
```

The server listens on `http://localhost:3000`. Try:

```sh
curl http://localhost:3000/healthz
curl http://localhost:3000/readyz
```

### Make it yours

1. Create a repository from this template or clone it.
2. Change the module path in `go.mod` to your own module path.
3. Update the module import paths in Go source files.
4. Rename the application in `configs/config.example.yaml`, `.env.example` and deployment files.
5. Review the license and security contact before publishing.

> The repository is designed to be used as a GitHub template. A dedicated interactive generator and optional feature profiles are planned as a follow-up; this initial baseline stays directly buildable and testable.

## ⚙️ Configuration

Configuration is loaded once at startup and validated before the application starts.

**Precedence (highest first):**

1. Process environment variables
2. Optional YAML file
3. Defaults in code

Set `APP_CONFIG` to load a YAML file. If it is unset, the application uses defaults and environment variables only.

Example environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `APP_NAME` | `go-template` | Service name |
| `APP_ENVIRONMENT` | `development` | Runtime environment |
| `APP_HTTP_HOST` | `0.0.0.0` | Bind address |
| `APP_HTTP_PORT` | `3000` | HTTP port |
| `APP_HTTP_READ_TIMEOUT` | `5s` | Request read timeout |
| `APP_HTTP_WRITE_TIMEOUT` | `10s` | Response write timeout |
| `APP_HTTP_IDLE_TIMEOUT` | `60s` | Keep-alive timeout |
| `APP_LOGGING_LEVEL` | `debug` in development | Log level |
| `APP_LOGGING_ENCODING` | `console` in development | `console` or `json` |

For local development, copy `.env.example` to `.env`; the Taskfile loads it for local tasks. Production deployments should inject environment variables directly through the runtime or secret manager. Never commit secrets.

## 🧪 Quality & security

| Command | Purpose |
| --- | --- |
| `task fmt` / `task fmt:check` | Format and verify Go source |
| `task lint` | golangci-lint |
| `task test` | Unit tests |
| `task test:race` | Race detector |
| `task test:cover` | Coverage report |
| `task vuln` | govulncheck |
| `task build` | Build the application |
| `task check` | Run local quality gates |
| `task sbom` | Generate CycloneDX SBOM |
| `task docker:build` | Build the production image |

Tests use the standard library testing package. Add assertion, mocking and integration-test dependencies when they provide value for a specific project.

## 🐳 Docker

Build and run the container:

```sh
docker build -t go-template:local .
docker run --rm -p 3000:3000 go-template:local
```

The image uses a multi-stage build and a minimal distroless runtime, runs as a non-root user and includes CA certificates for outbound TLS.

## 📦 Releases

Create and push a semantic version tag to publish cross-platform binaries:

```sh
git tag v0.1.0
git push origin v0.1.0
```

GitHub Actions uses GoReleaser to build Linux, macOS and Windows artifacts and attach SHA-256 checksums to the GitHub Release. Preview a release locally with `task release:snapshot`.

## 🤝 Contributing

Issues and pull requests are welcome. Run `task check` before submitting changes.

Use **Gitmoji + Conventional Commits**:

```text
✨ feat(http): add request timeout middleware

Add a bounded request timeout to protect the service from
handlers that do not complete in a reasonable time.
```

Format: `<gitmoji> <type>(<scope>): <description>`. Keep subjects concise; use the body for context and standard trailers for issue references.

## 📄 License

Licensed under the MIT license. See [LICENSE](LICENSE).

---

<div align="center">

Made with ❤️ by **Tilt**.

</div>
