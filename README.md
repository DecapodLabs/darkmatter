# Darkmatter

Explore how a repository changes over time. Inspect source structure, work and verification evidence at a selected revision. Local observation works without a cloud account.

## Run locally

Use the Go toolchain declared in `go.mod`. From the repository root, build the client and open the synthetic demonstration.

```sh
CGO_ENABLED=0 go build -o darkmatter ./cmd/darkmatter
./darkmatter --fixture
```

To inspect a checkout, run `./darkmatter --repo /path/to/repository --read-only`. Check the displayed revision before interpreting evidence. Missing records do not establish that a check passed.

## Check a change

```sh
go test -count=1 ./...
node --test web/darkmatter-ui.test.mjs web/morphogenesis/*.test.mjs
```

The local build uses an embedded web interface. Optional integrations require their own configuration. Hosted services must independently authorize every operation. Never commit credentials, personal paths or live customer data.

The Darkmatter client is available under the [MIT License](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES.md).
