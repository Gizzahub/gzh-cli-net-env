# gzh-cli-net-env

## Development workflow

Agents follow `gzh-cli-devbox:AGENTS.md#development-workflow` for the shared
board, worktree lifecycle and verification rules. Use this repository's
`.ce/task-runtime.yaml` and keep cards and receipts in the DevBox.
For documentation edits, check the diff and relevant links or configuration.

- GitLab CI is not required to build, test, or contribute. GitHub Actions and
  server-side branch rules are separate and must still be respected where present.
- Preserve in-file locked regions. Do not change machine-global installed tools
  or unrelated repositories as part of this repository's workflow.

LLM-optimized guidance for gzh-cli-net-env.

**Module**: `github.com/gizzahub/gzh-cli-net-env` | **Binary root cmd**: `net-env` |
**Consumer Go**: 1.26+ | **Development/CI toolchain**: see `toolchain` in `go.mod`

Network Environment Management Library for the gzh-cli ecosystem: detects the
active network (WiFi SSID / IP / gateway / DNS) and manages named profiles.

> **Status**: Remote `github.com/Gizzahub/gzh-cli-net-env` exists. Registered in the
> devbox `.gz-project.yaml` (path-based); may still be absent from `.gz-git.yaml`
> until workspace sync registration is updated.

Use [the CI declaration](dva.yml) and `dva ci --list --json` to choose a gate.
Follow `quality:verification-workflow` for evidence. The optional `dva ci context`
profile requires CE and checks resolved documentation references locally.

## Quick Start

```bash
make build     # Build
make test      # Run tests
make check     # fmt + lint + test
make tidy      # go mod tidy
```

## Commands

| Command                 | Purpose                                    |
|-------------------------|--------------------------------------------|
| `net-env status`        | Show current network state                 |
| `net-env watch`         | Monitor network changes                    |
| `net-env profile list`  | List saved profiles                        |
| `net-env profile show <name>` | Show one profile                     |
| `net-env profile init`  | Create/initialize a profile                |
| `net-env profile delete <name>` | Delete a profile                   |

## Absolute Rules

**DO**: Select verification for the change using the CI declaration above · Keep platform branches (macOS/Linux)
symmetric in `network_detector.go` · Store profiles as YAML under the config dir.

**DON'T**: Hard-code the config path — honor `GZH_CONFIG_DIR` · Duplicate utilities
that belong in `gzh-cli-core`.

> **Core dependency**: This module depends on `gzh-cli-core` for config directory
> resolution (`config.GetConfigDirectory`, `config.EnsureConfigDirectory`). Import
> `github.com/gizzahub/gzh-cli-core/config` for shared utilities.

## Key API

```go
import netenv "github.com/gizzahub/gzh-cli-net-env/cmd/netenv"

cmd := netenv.NewRootCmd()  // used by gzh-cli wrapper
```

## Configuration

Profiles stored in `~/.config/gzh-manager/net-env/profiles/*.yaml`

Override with `GZH_CONFIG_DIR` environment variable.

## Platform Support

| Feature | macOS | Linux |
|---------|-------|-------|
| WiFi SSID detection | airport | iwgetid/nmcli |
| IP detection | net.InterfaceAddrs | net.InterfaceAddrs |
| Gateway detection | route | ip route |
| DNS servers | /etc/resolv.conf | /etc/resolv.conf |

## Module

`github.com/gizzahub/gzh-cli-net-env` — Consumer Go 1.26+; development and CI
use the toolchain declared in `go.mod`.

## CLI output v2

Use status --output text for tables. Use --details on status and profile list for the old verbose display.

Declare each Cobra command at construction with gzh-cli-core/cli.
Use AddOutputV2Flags for documents and DeclareTextOutput for text or help.
Keep child arguments, saved artifacts and terminal output separate.
Explicit flags override GZH_OUTPUT and agent detection. JSON defaults to full,
pretty output. --llm selects compact summary JSON. Without a projection the
summary keeps all fields. Use --json --compact for one-line full results.
The CI test TestCLIOutputPolicy checks the registered tree including hidden commands.
