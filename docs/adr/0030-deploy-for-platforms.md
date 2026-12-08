# 0030. tern deploy for hosting platforms

- Status: Accepted
- Date: 2026-12-08

## Context

`tern deploy` runs any provider it doesn't have built in as a program, `tern-deploy-<name>`, with the deployment as JSON on its standard input (ADR 0016). A hosting platform can ship its own provider that way. Two things are missing for the platforms that serve static files without starting the app (ADR 0029):

- **The build.** Each provider builds the app itself. A platform's provider would have to know how to run `tern build -out` for the platform's system, with the same flags every time.
- **Previews.** Platforms give each branch its own deployment at its own URL. `tern deploy` only knows a target's one release, so a provider has no way to be asked for a preview, or to remove one.

Logs already have an action (`logs`). Databases, caches and storage a platform manages reach the app through its environment, which the platform's plugin reads (ADR 0029), so they need nothing here.

## Decision

### The build output, when a target asks for it

A target with `"build": "output"` is built by `tern deploy` before its provider runs:

```json
"deploy": {
  "production": { "provider": "acme", "build": "output", "goos": "linux", "goarch": "amd64" }
}
```

Tern runs `tern build -out .tern/deploy/<target>` for `goos`/`goarch` (default `linux`/`amd64`, CGO off) and adds the directory to the JSON as `"output"`, an absolute path. Without `build`, nothing changes: the provider builds as it needs. It is the target's choice rather than something Tern asks the provider, because an older provider that didn't understand a question might deploy instead of answering it.

### Previews

A target with `"previews": true` takes `-preview`:

```
tern deploy production -preview           # this branch's preview
tern deploy production -preview fix-login # a preview of that name
tern deploy production -preview -remove   # take this branch's preview down
```

The provider is called with `"action": "preview"` or `"preview-remove"`, and

```json
"preview": { "name": "fix-login", "branch": "fix/login", "commit": "1a2b3c4…" }
```

`name` is the branch's name made safe for a host name (lowercase letters, digits and dashes, at most 40 characters), or the name given. The provider prints the preview's URL. Without `"previews": true`, `-preview` is an error: a provider written before previews would take the call for a deploy of the target itself. The built-in providers have no previews.

### The protocol version

The JSON gets `"protocol": 2`. Version 1 is everything before this ADR; a provider can check the field to know `output` and `preview` may be there. Fields are only added within a version.

## Consequences

- A platform's provider gets the same build output on every machine and in CI, and only uploads it.
- Previews per branch work with any provider that implements them, and stay off for those that don't.
- Existing providers and `tern.json` files keep working unchanged.
