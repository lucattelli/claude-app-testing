# Follow-Ups

A mobile-friendly web app for tracking follow-up items: create an item, add
dated updates to it over time, and always see what's due next on the
dashboard.

## Running

```sh
go run ./cmd/followup
```

Then open http://localhost:8080 and sign up.

### Configuration (environment variables)

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP port to listen on |
| `DB_PATH` | `followup.db` | Path to the SQLite database file (created automatically) |
| `SESSION_COOKIE_SECURE` | `true` | Set to `false` for local development over plain HTTP |

## Development

```sh
go build ./...
go vet ./...
```
