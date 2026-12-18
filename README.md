# Darkmatter

**See how your code fits together, what changed, and which checks still apply.**

Darkmatter turns a Git checkout into an interactive map. Follow a dependency from one module to another, step back through revisions, then open the source that explains the change. If you use [Decapod](https://github.com/DecapodLabs/decapod), you can also inspect agent work, decisions, and verification records alongside the code.

[Quick start](#quick-start) · [Explore a change](#explore-a-change) · [Local repositories](#local-repositories) · [Terminal](#terminal) · [Contributing](#contributing)

![Darkmatter showing the Observatory Core reference architecture. The dependency map marks a cycle between domain modules and shows the revision, detected languages, and verification controls.](docs/images/observatory.png)

*Observatory Core is a synthetic preview. The two red cycle markers are a good place to start an investigation.*

## Quick start

You need Git and Go 1.27.3 or newer. The [Go module](go.mod) selects Go 1.27.4. The executable embeds the browser interface, so you can run the demo without Node, a cloud account, or a local Decapod database.

```sh
git clone https://github.com/DecapodLabs/darkmatter.git
cd darkmatter
CGO_ENABLED=0 go build -o darkmatter ./cmd/darkmatter
./darkmatter --fixture --browser
```

Open [127.0.0.1:3000](http://127.0.0.1:3000) if the browser does not open automatically. The demo uses built-in sample data. Press **Ctrl+C** in the terminal to stop the server.

## Explore a change

Imagine you changed a shared module and want to know which callers deserve a closer look.

1. **Find the module in Mesh.** Check the repository and commit at the top of the workspace. Select a component to inspect the relationships Darkmatter found.
2. **Follow a caller in Matrix.** Look for a dependency that crosses a component boundary. Open **Source** to check the import or declaration behind it.
3. **Compare revisions in Spacetime.** Move to an earlier revision and look for when the relationship appeared.
4. **Check Custody.** Compare the revision attached to a verification record with the code you are reviewing. A passing check from an earlier commit may no longer apply.

A missing edge can mean the extractor did not examine a file or support its language. Check the source before you conclude two components are independent.

## Local repositories

Start with one checkout in read-only mode. The server listens on loopback by default.

```sh
./darkmatter --repo /path/to/checkout --read-only --browser
```

| What you want to inspect | Command |
| --- | --- |
| Two local repositories | `./darkmatter --repos /path/to/api,/path/to/web --read-only` |
| Decapod repositories directly under a directory | `./darkmatter --scan ~/src --read-only` |
| A saved JSON snapshot | `./darkmatter --snapshot ./snapshot.json --read-only` |
| A server with no window or browser launch | `./darkmatter --repo . --read-only --no-open` |

Git supplies the source and revision history. Decapod records live in each checkout’s `.decapod/data/decapod.db`. Cloning a repository does not bring another engineer’s local database with it. A saved snapshot shows the state at capture time.

**Keep local data local.** Read-only mode disables local agent actions. Keep credentials, snapshots, databases, and private work records out of Git.

## Terminal

Print a single frame of the sample proofs view, or run the interactive terminal interface against your own checkout.

```sh
./darkmatter tui --fixture --view proofs --once
./darkmatter tui --repo /path/to/checkout
```

The terminal views are `overview`, `capsules`, `agents`, `blockers`, `specs`, and `proofs`. Run `./darkmatter --help` or `./darkmatter tui --help` for the full option list.

## Contributing

Start with the [CLI](cmd/darkmatter/main.go), [HTTP server](internal/server), [repository analysis](internal/manifold), or [browser workspace](web/morphogenesis). The [embedded asset list](web/embed.go) connects the frontend to the Go executable.

Run the Go and JavaScript tests from the repository root with Go and a current Node.js installation.

```sh
go test -count=1 ./...
node --test web/darkmatter-ui.test.mjs web/morphogenesis/*.test.mjs
```

Use synthetic repositories in tests and screenshots. For a rendering bug, include the view, viewport size, and steps to reproduce it.

## License

Darkmatter is released under the [MIT License](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES.md) for bundled components and dependencies.
