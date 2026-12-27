# 🐉 draco

A terminal tool for documenting deployments: it builds a task's **deployment
document** from its issue and commits, publishes the sprint's **QA report**,
**exports** a task's page to text and finds **technical debt** in your repos.
No AI.

> **Status: in development.** The core (phase 2) and command mode (phase 3)
> are done: `help`, `version`, `update`, `init`, `project`, `profile` and
> `template` (configuration), `g` (deployment document), `qa` (QA report),
> `f` (export) and `backlog scan` (technical debt); the ones that publish
> support `--dry-run`. Visual mode is done too: `draco` with no arguments
> opens the home screen, Projects, Generate and QA report (through
> publishing), Export, Backlog and Settings (connection, profiles and QA). It
> also tells you when a new version is out, and has a command bar (`/`) with
> suggestions that opens each screen with the data from the line, help and
> nine themes with live preview. `Ctrl+K` searches actions, settings, projects
> and recent documents. Phase 7
> redesigned how each screen uses the terminal width: list and detail side by
> side, a rendered document preview and counters in QA. Next up is v1.0.
> Binaries have been published under Releases since `v0.1.0`. See
> [`docs/roadmap.md`](docs/roadmap.md) (in Spanish).

> **Language:** the interface is in Spanish for now. The
> [user guide](docs/user-guide.md) quotes on-screen text as it appears, with
> its English translation.

## What it does

| Feature | What it produces |
|---|---|
| **Deployment document** | A page listing the files that change, grouped by folder and linked to their commit, plus the «A considerar» (things to consider) checklist. If the page already exists, draco updates it **without losing what the team wrote by hand** |
| **QA report** | The checks table for every task in the sprint (or in the last 10 business days in Kanban mode). A query that fails shows as «?», never as a failed check |
| **Export** | The text of the page that mentions a task, ready to save as `.txt` |
| **Technical backlog** | Hotspots, large files, code without tests, TODO/FIXME and vulnerable dependencies in your local repos, proposed as tasks. No network |

## Installation

**Windows (PowerShell):**

```powershell
iwr -useb https://raw.githubusercontent.com/kaelence-01/draco-hq/main/scripts/install.ps1 | iex
```

**Linux, macOS and WSL:**

```bash
curl -fsSL https://raw.githubusercontent.com/kaelence-01/draco-hq/main/scripts/install.sh | sh
```

The script downloads the binary from the latest release, checks its SHA-256
against `checksums.txt`, copies it to `%LOCALAPPDATA%\Programs\draco` or
`~/.local/bin` and adds that folder to your PATH. In a new terminal:

```bash
draco init        # credentials, space and first project (or draco › Configuración)
```

You can also download it by hand from
[Releases](https://github.com/kaelence-01/draco-hq/releases/latest). After
that, `draco update` installs each new version after checking its SHA-256,
and draco tells you when one is available.

**Full user guide:** [`docs/user-guide.md`](docs/user-guide.md)
(installation, configuration, visual mode, commands, templates and
troubleshooting).

## Two ways to use it

**Command mode**, for scripts, CI and anyone who already knows the commands:

```bash
draco g -i OPS-7 -b a1b2c3d          # deployment document
draco qa -s 12 -m Pagos              # QA report for sprint 12
draco f -i OPS-7                     # export the OPS-7 page
draco backlog scan                   # technical debt
```

**Visual mode**: `draco` with no arguments opens an interface inside the
terminal, with menus, lists to pick commits, a document preview, location
search and a command bar (`/`) with autocompletion.

## Not tied to one platform

Each **profile** combines a tracker, a document destination and a template:

```yaml
# ~/.config/draco/config.yaml
default_profile: team
profiles:
  team:
    tracker: { provider: jira }
    docs:    { provider: confluence, space: DEV }
  external:
    tracker: { provider: jira }
    docs:    { provider: markdown, path: ./docs/deployments }
```

Today: **Jira**, **Confluence** and **local Markdown** (`.md` files in a
folder), plus local git. The architecture supports GitHub, GitLab, Azure
DevOps, Linear or Notion as new adapters
([`docs/arquitectura/proveedores.md`](docs/arquitectura/proveedores.md), in
Spanish).

The structure of the documents comes from editable **templates**: a team can
change the checklist, the title or the whole document without recompiling,
from `.draco/templates/` in its repo or `~/.config/draco/templates/`.

## Development

Requirements: Go 1.26 and GNU Make.

```bash
make                     # lists every shortcut
make run args="help"     # draco without installing it (go run .)
make test                # tests (no network: test doubles, fake servers and temporary repos)
make lint                # gofmt + go vet
make test pkg=./internal/qa run=Kanban v=1
make golden              # regenerates the goldens after an intentional change
```

Layout:

```
main.go, cmd/            command mode
internal/
  deploy/ qa/ fetch/     flows, with no terminal input or output
  backlog/               technical debt detectors
  document/              Markdown documents from templates
  provider/              neutral model and ports
    atlassian/ markdown/ git/   adapters
  profile/               builds the adapters for the profile
  config/                config.yaml and environment variables
  installer/ updater/    install on first run and draco update
scripts/
  install.sh, install.ps1  one-command install
  release.sh, promote.sh   release and develop → main (make release, make promote)
docs/
  user-guide.md          user guide
  roadmap.md             phases, status and decisions
  release.md             how a version is released
  arquitectura/          design of providers and templates
  bitacora/fase-N/       devlog: one entry per change, with its reasoning
  security/              security patterns
```

Internal docs (roadmap, architecture, devlog and security patterns) are in
Spanish.

### How we work

- Every change starts from `develop` in `feature/<topic>`
  (`make start name=<topic>`), is **a single commit** and reaches `develop`
  through a PR (`make push`, `make pr`, `make merge`, `make finish`; or all
  at once with `make ship`). `main` only receives what has been integrated.
- Every change comes with its devlog entry in `docs/bitacora/fase-N/`;
  `make check` verifies that, the formatting and the tests before the commit.
- No organization data in the code, the tests or the docs: instance URLs,
  project keys, IDs and names go to the configuration
  ([`docs/security/patrones-seguros.md`](docs/security/patrones-seguros.md)).

## Origin

draco is the successor of **gtt** ([`geomark27/deploy-doc`](https://github.com/geomark27/deploy-doc)),
a CLI that is now frozen. Its logic was ported here, separated from the
terminal and decoupled from Atlassian.

## License

[MIT](LICENSE)
