<div align="center">

# go-template

**A composable Go project generator by [Tilt](https://github.com/tiltful).**

[![CI](https://img.shields.io/github/actions/workflow/status/tiltful/go-template/ci.yml?branch=main&style=flat-square&logo=github&label=CI)](https://github.com/tiltful/go-template/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/tiltful/go-template?style=flat-square)](LICENSE)

**Start small. Select your stack. Grow deliberately.**

</div>

---

## 🚀 Generate a project

Install [Copier](https://copier.readthedocs.io/) with uv:

```sh
uv tool install copier
```

Generate a project interactively:

```sh
copier copy gh:tiltful/go-template ./my-project
```

Copier asks for the project name, Go module path, architecture, HTTP stack and database access layer. The generated project is independent of this repository and records its template answers in `.copier-answers.yml`.

To use a specific template release:

```sh
copier copy --vcs-ref v0.1.0 gh:tiltful/go-template ./my-project
```

Copier can later apply template updates while accounting for local changes:

```sh
copier update
```

## 🧩 Current choices

| Dimension | Options | Default |
| --- | --- | --- |
| Architecture | Modular, DDD starter layout | Modular |
| REST | Gin, standard library `net/http` | Gin |
| PostgreSQL access | None, GORM, sqlx, sqlc | None |

### Database choices

| Option | What it gives you | Best fit |
| --- | --- | --- |
| **GORM** | ORM, model mapping, associations and migrations API | Fast CRUD development and model-centric applications |
| **sqlx** | Thin extensions to `database/sql`, named queries and struct scanning | Explicit SQL without code generation |
| **sqlc** | Generates type-safe Go code from handwritten SQL | SQL-first applications where query control and compile-time types matter |

These are mutually exclusive generator choices. The template does not install all three. GORM and sqlx include PostgreSQL connection helpers; sqlc includes a starter schema/query set and a `task db:generate` task. The sqlc choice uses pgx and requires running generation after installing the selected toolchain.

## 🏗️ Design principles

- **Uber Fx + Zap** for dependency composition, lifecycle and structured logs.
- **Viper** for environment-first configuration with optional YAML.
- **Standard `net/http` server** with explicit timeouts and graceful shutdown.
- **Gin or stdlib routing** selected at generation time.
- **Only selected database dependencies** are added to the generated `go.mod`.
- **No speculative dependencies:** integrations are included only when selected.
- **Gitmoji + Conventional Commits**, CI, linting, tests, Docker, GoReleaser and SBOM tooling.

## 🛠️ Template development

The Copier source lives in `template/`; `copier.yml` defines the questionnaire. Files ending in `.jinja` are rendered during generation. The repository root is the template-maintenance project, not the output of the generator.

Run template changes through generation tests for every supported option combination before publishing a release.

## 📄 License

MIT — see [LICENSE](LICENSE).

<div align="center">Made with ❤️ by <b>Tilt</b>.</div>
