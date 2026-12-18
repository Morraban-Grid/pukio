# Technology Stack

Every component is free and open source: no paid licenses, no cloud services and no
accounts are required to build, run, test or deploy Pukio.

| Layer | Choice | License | Why |
|---|---|---|---|
| Backend language | Go 1.24+ | BSD-3 | Fast, single static binary, great standard library |
| HTTP | `net/http` + `ServeMux` (Go 1.22 method patterns) | BSD-3 | No framework needed; zero dependencies |
| Database | SQLite (embedded) | Public domain | No server to install or pay for; perfect for a single-store POS |
| SQLite driver | `modernc.org/sqlite` | BSD-3 | Pure Go, no CGO, trivial cross-compilation |
| Password hashing | `golang.org/x/crypto/bcrypt` | BSD-3 | Standard, slow-by-design password hashing |
| Sessions | Opaque random tokens + `crypto/rand`, `crypto/sha256` (stdlib) | BSD-3 | Revocable, no JWT library needed |
| Frontend language | TypeScript 5 (strict) | Apache-2.0 | Type safety end to end |
| UI library | React 19 | MIT | Mature component model |
| Build tool | Vite | MIT | Fast dev server and production build |
| Routing | React Router | MIT | Client-side navigation |
| Styling | Plain CSS (design tokens as CSS variables) | n/a | No runtime or build dependency |
| Backend tests | `testing` package | BSD-3 | Standard library |
| Frontend tests | Vitest | MIT | Vite-native test runner |
| Screenshots | Playwright (Chromium) | Apache-2.0 | Reproducible README images |
| CI | GitHub Actions | Free for public repos | Build and test on every push |
| Packaging | Docker (optional) | Apache-2.0 | One-command run |

## Conventions

- All code, comments, commit messages, API fields and documentation are written in **English**.
- Money is an integer in minor units (cents). Tax and discount rates are integers in
  basis points (1800 = 18.00%). Floating point is never used for money.
- The API is JSON over HTTP under `/api`.
