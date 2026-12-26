# Architecture Decision Records

An ADR captures one significant decision: the context, what was decided, and the consequences. ADRs are not rewritten once accepted; if a decision changes, a new ADR supersedes the old one.

| # | Title | Status |
|---|---|---|
| [0001](0001-use-real-svelte.md) | Use the official Svelte compiler instead of a custom component language | Accepted |
| [0002](0002-client-rendering-first.md) | Ship client-side rendering first, SSR in v0.2 | Accepted |
| [0003](0003-route-files-as-go-packages.md) | Route directories are Go packages, with Go-safe names | Accepted |
| [0004](0004-ssr-with-embedded-quickjs.md) | Server-side rendering with embedded QuickJS | Accepted |
| [0005](0005-selective-reloading.md) | Selective reloading of layout data | Accepted |
| [0006](0006-plugins.md) | A small plugin interface on top of net/http | Accepted |
| [0007](0007-ssr-throughput-and-memory.md) | Server-rendering throughput and memory | Accepted |
| [0008](0008-oauth-and-oidc.md) | OAuth 2.0 and OpenID Connect, as a client and as a provider | Accepted |
| [0009](0009-experimental-go-script.md) | Experimental `<script lang="go">` | Accepted (experimental) |
| [0010](0010-live-components.md) | Live components | Accepted |
| [0011](0011-native-rendering.md) | Native rendering | Accepted |
| [0012](0012-accounts.md) | User accounts | Accepted |
| [0013](0013-native-rendering-phase-2.md) | Native rendering, phase 2 | Accepted |
| [0014](0014-logging.md) | Logging | Accepted |
| [0015](0015-security-signals.md) | Security signals | Accepted |
| [0016](0016-tern-deploy.md) | tern deploy | Accepted |
| [0017](0017-tracing.md) | Tracing | Accepted |
| [0018](0018-error-reports.md) | Error reports | Accepted |
| [0019](0019-teams.md) | Teams and the audit log in accounts | Accepted |
| [0020](0020-billing.md) | Billing with Stripe | Accepted |
| [0021](0021-rendering-on-demand.md) | Rendering on demand and caching | Accepted |
| [0022](0022-keep-boxed-values.md) | Keep boxed values in native rendering | Accepted |
| [0023](0023-apps-over-mcp.md) | Apps over MCP | Accepted |
| [0024](0024-admin-screens.md) | Admin screens from Go structs | Accepted |
| [0025](0025-search.md) | Full-text search | Accepted |
| [0026](0026-svelte-compiler-in-go.md) | Svelte's compiler in Go | Proposed |
| [0027](0027-secure-by-default.md) | Secure by default | Accepted |
| [0028](0028-typed-sql.md) | Typed SQL from .sql files | Accepted |
| [0029](0029-build-output.md) | A build output for hosting platforms | Accepted |
| [0030](0030-deploy-for-platforms.md) | tern deploy for hosting platforms | Accepted |
| [0031](0031-tern-ui-for-developer-tools.md) | Tern UI for developer tools and dashboards | Accepted |
| [0032](0032-tern-ui-for-platforms.md) | Tern UI for platform dashboards, and a code editor | Accepted |
| [0033](0033-pdf-generation.md) | PDF documents from Svelte templates, laid out in Go | Accepted |
| [0034](0034-tern-native.md) | Tern Native: Svelte components as native iOS views, compiled to Go | Proposed |
| [0035](0035-native-gestures-and-device-apis.md) | Tern Native: gestures and device APIs, web standards first | Proposed |
| [0036](0036-tern-ui-on-tern-native.md) | Tern UI on Tern Native: the top layer and native mappings | Proposed |
| [0037](0037-native-accessibility.md) | Tern Native accessibility: one mapping in Go, thin hosts | Proposed |
| [0038](0038-renderer-in-several-packages.md) | The compiled renderer in several Go packages | Accepted |

## Template

```markdown
# NNNN. Title

- Status: Proposed | Accepted | Superseded by NNNN
- Date: YYYY-MM-DD

## Context
## Decision
## Consequences
```
