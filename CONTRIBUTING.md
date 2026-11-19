# Contributing

BackupBinder is free software under the [GNU General Public License v3.0 or later](LICENSE).

## Before you change the product

Read [AGENTS.md](AGENTS.md). That file is the contract for the CLI, MCP catalog, addons, destinations, and restore path. Prefer a smaller interface and a safe restore into empty scratch over new transports or dashboards.

Operator handbook (install, check, extend, trouble): [`site/docs/`](site/docs/index.html). Product framing: [PRODUCT.md](PRODUCT.md).

## Develop in this checkout

```sh
./run setup          # var/, restic into .tools/, build bin/backupbinder
./run check          # gofmt check, go vet, go test ./...
./run e2e            # end-to-end CLI/agent contract tests
./run serve          # localhost UI on 127.0.0.1:47831
```

`./run` without arguments prints the full command list.

## Extensions

New site types and destination kinds should be declarative JSON. Copy `internal/addon/wordpress.json` or a file under `internal/destination/`, place overrides in `addons/` or `destinations/` next to the binary, and prove capture/restore or URL + credential mapping with a test. Do not add arbitrary shell or process privileges to an extension. Details: [Extend](site/docs/extend.html).

## Secrets in tests and reviews

Never print or commit database passwords, destination keys, or restic passwords. Keep them out of site JSON, fixtures meant for the public tree (use obvious fakes), and tool/CLI output.

## Pull requests

Keep the change focused. Match the voice and safety rules already in the handbook and `AGENTS.md`. Say what you proved (unit, `./run check`, `./run e2e`, or a manual `verify_backup` / `test_restore`).
