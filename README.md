# env
<img src="docs/img/badges.svg">

Environment access for a server, a tool or a test: `os.Getenv` (+ `KEY_FILE`, `.env` fallback, module keyring). Server code, without build tags: no page imports it, and a Cloudflare Worker reads its bindings from its own runtime (`webtyp.com/cloudflare`), never through `env`.

```go
import "webtyp.com/env"

port := env.Get("PORT")                 // "" if unset
dsn, err := env.Require("DATABASE_URL") // error if unset
host := env.GetOr("HOST", "localhost")
if v, ok := env.Lookup("KEY"); ok { ... }
env.Set("KEY", "value")
flag := env.Arg("port") // -port=8080 / -port 8080
```

Low-level `.env` path override: `env.LookupAt("KEY", "/path/to/.env")`.

A tool that must save a setting writes it with `env.WriteAt("KEY", "value", "/path/to/.env")` (replaces that key's line or appends one). `.env` holds configuration that changes without recompiling, never a secret (skill **secrets**).

Lookup order is: process environment → `KEY_FILE` in the process environment → `.env` file in the directory → the module's keyring namespace.
Docker hands secrets to the container as files, so `KEY_FILE=/run/secrets/key` allows the app to read it without changes; if the file cannot be read, one line is written to standard error (`env: KEY_FILE=<path> cannot be read: <error>`).
Secrets are declared in the project's `config/deploy.go` and typed in the `webtyp` wizard ([DEPLOY_SECRETS_FLOW](https://github.com/webtyp/docs/blob/main/diagrams/DEPLOY_SECRETS_FLOW.md)).
