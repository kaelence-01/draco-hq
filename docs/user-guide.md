# draco user guide

draco documents deployments from the terminal:

- it builds a task's **deployment document** from its issue and its commits;
- it publishes the **QA report** for a sprint or for the last few days;
- it **exports** a task's document to text;
- it finds **technical debt** in your local repos.

It works with Jira and Confluence, or with a folder of Markdown files instead
of Confluence. It does not use AI.

This guide matches the version of draco in the same commit: the one on `main`
matches the latest release. For any command, `draco help <command>` shows its
full help.

**About the language.** draco's interface is in Spanish for now. This guide
quotes menus, screens and messages exactly as they appear on screen, with the
English translation the first time: **Configuración** (Settings),
«A considerar» (things to consider). Configuration keys, commands and flags
are the same in any language.

**Contents**

1. [Installation](#1-installation)
2. [Getting started](#2-getting-started)
3. [Concepts: projects, profiles and configuration](#3-concepts-projects-profiles-and-configuration)
4. [Visual mode](#4-visual-mode)
5. [Command mode](#5-command-mode)
6. [Templates](#6-templates)
7. [Troubleshooting](#7-troubleshooting)
8. [Uninstall](#8-uninstall)

---

## 1. Installation

### With one command

**Windows (PowerShell):**

```powershell
iwr -useb https://raw.githubusercontent.com/kaelence-01/draco-hq/main/scripts/install.ps1 | iex
```

**Linux, macOS and WSL:**

```bash
curl -fsSL https://raw.githubusercontent.com/kaelence-01/draco-hq/main/scripts/install.sh | sh
```

The script:

1. downloads the binary for your system from the latest release;
2. checks its SHA-256 against the `checksums.txt` of the same release, and
   installs nothing if they don't match;
3. copies it to `%LOCALAPPDATA%\Programs\draco` (Windows) or `~/.local/bin`
   (Linux and macOS);
4. adds that folder to your PATH if it isn't there (Windows: your user PATH;
   Linux and macOS: a line in `~/.bashrc` or `~/.zshrc`).

Open a new terminal and check with `draco version`.

Options:

| Variable | Purpose |
|---|---|
| `DRACO_VERSION=v0.3.0` | Installs that version instead of the latest |
| `DRACO_INSTALL_DIR=<folder>` | A different install folder (`install.sh` only) |

In PowerShell, set the variable before the command: `$env:DRACO_VERSION = "v0.3.0"`.

WSL and Windows are separate systems: if you use draco in both, install it in
each one.

### By hand

1. From [Releases](https://github.com/kaelence-01/draco-hq/releases/latest),
   download the binary for your system (`draco-windows-amd64.exe`,
   `draco-linux-amd64`, `draco-linux-arm64`, `draco-darwin-amd64` or
   `draco-darwin-arm64`) and `checksums.txt`.
2. Check the hash:
   - Windows: `Get-FileHash .\draco-windows-amd64.exe` and compare it with its
     line in `checksums.txt`;
   - Linux: `sha256sum -c checksums.txt --ignore-missing`;
   - macOS: `shasum -a 256 -c checksums.txt --ignore-missing`.
3. Run it. The first time, it offers to install itself in the same folder as
   the script does and to add that folder to your PATH.

The binaries are not signed:

- **Windows SmartScreen** may ask for "More info → Run anyway";
- **macOS** may require `xattr -d com.apple.quarantine <binary>`.

### Update

```bash
draco update            # downloads, checks the SHA-256 and replaces the executable
draco update --check    # only checks whether there is a new version
```

draco tells you when there is a new version: in command mode, when a command
finishes; in visual mode, in the header. It checks GitHub at most once a day
and never in pipes or CI. `DRACO_NO_UPDATE_CHECK=1` turns it off.

---

## 2. Getting started

You need:

- your Atlassian **email**;
- an **API token**, created at
  <https://id.atlassian.com/manage-profile/security/api-tokens>;
- your **site URL** (`https://<your-site>.atlassian.net`);
- the **Confluence space** where the documents go;
- the **paths to your repos** (backend and frontend) and their organization
  or workspace in the VCS: that is the project.

It is the same information gtt asked for. There are two ways to set it up:

- **Visual mode:** run `draco` and open **Configuración** (Settings). If
  there is no configuration, it starts as a wizard: connection (with the
  space), account check and the first project.
- **Command mode:** `draco init` asks the same questions as text prompts.

Profiles are optional: you don't need one to publish to Confluence.

### Coming from gtt?

Don't configure anything again. If draco has no configuration yet and gtt's
exists (`~/.config/gtt/config.yaml`, or `~/.config/deploy-doc/` in old
versions), both paths offer to import it:

- `draco init` asks «¿Importarla?» (import it?); Enter imports it and only
  checks the account;
- the Settings wizard first opens **Importar de gtt** (import from gtt):
  `enter` imports it, `n` sets everything up from scratch.

Credentials, space, projects (with their checklist and backlog settings) and
the default project carry over as they are. A summary is shown without the
token, and gtt's configuration is not modified: you can keep using both.

- **QA report:** gtt kept the Jira project, statuses and fields in its code;
  draco reads them from `qa_jira`. If you used the QA report, fill it in once
  with `draco qa setup` (or `d` in Configuración › QA): you pick from lists,
  without typing ids.
- **gtt and draco on different systems** (one on Windows and the other on
  WSL): each one has its own home folder and draco can't find gtt's. Copy the
  file to draco's folder on the other system, or set up from scratch.

The token is hidden while you type it. Everything is saved in
`~/.config/draco/config.yaml` (on Windows,
`%USERPROFILE%\.config\draco\config.yaml`), readable only by your user.

Then try it without publishing anything:

```bash
draco g -i OPS-7 -b a1b2c3d --dry-run
```

If you'd rather not publish to Confluence while you try it, create a profile
whose destination is **Carpeta Markdown local** (local Markdown folder): the
documents are saved as `.md` files.

---

## 3. Concepts: projects, profiles and configuration

### Project

A project describes where your repos are and how to link to them. Generating
a document needs one:

- `backend_path` and `frontend_path`: the folders of the local clones;
- `backend_repo` and `frontend_repo`: their names in the VCS (if left empty,
  the folder name);
- `vcs_host` and `vcs_org`: the VCS host and organization or workspace;
- `confluence_space_key`: the space for its documents, if it isn't the one in
  **Conexión** (Connection; without profiles) or the profile's. It only
  applies when the destination is Confluence: a Markdown profile ignores it;
- `profile`: its profile, if it isn't the default one (see below).

The default project is used by Generate, Backlog and `draco template` (for
the profile and the repo's `.draco/templates`) when you don't pick another
one with `-p`.

If you work on several projects (a large system and standalone services, in
other workspaces and spaces), create one project for each: each one carries
its repos, its workspace, its space and, if needed, its profile. Switching
projects (`-p`, or picking one in **Proyectos**) switches all of that
together.

### Profile (optional)

A profile says **where the tasks come from** (the tracker, Jira today) and
**where the documents go** (Confluence with its space, or a Markdown folder).
Optionally, it also says which templates to use.

- A configuration without profiles works as the implicit `atlassian` profile:
  Jira and Confluence with `confluence_space_key`, like gtt.
- It's useful when you need another destination (a Markdown folder to review
  before publishing), another space for a whole team or another template.
- When generating, the profile comes from `--profile`; otherwise from the
  project (`profile:`); otherwise from the default profile. That way a project
  can be documented with another template or destination without passing
  `--profile` every time.
- The QA report and Export don't work on a project: they use the default
  profile, or another one with `--profile`.
- A profile used by any project can't be deleted: first change those
  projects' profile.
- When you add the first profile, the implicit one is saved too, so nothing
  changes. With profiles, the default space comes from each profile
  (`docs.space`) and the top-level `confluence_space_key` is no longer used;
  `--space` and a project's `confluence_space_key` still win over the
  profile's.

### The configuration file

An example with the main fields and made-up data. You don't need to write it
by hand: Configuración (visual mode), `draco init`, `draco project` and
`draco profile` create it. In paths, a leading `~` is your home folder
(`~/code`, or `~\code` on Windows).

```yaml
# What you need, the same as gtt
atlassian_email: you@example.test
atlassian_token: <your token>
base_url: https://<your-site>.atlassian.net
confluence_space_key: DEV                # the documents' space (without profiles)

default_project: pagos
projects:
  pagos:
    backend_path: /home/your-user/code/pagos-api
    backend_repo: pagos-api
    frontend_path: /home/your-user/code/pagos-web
    frontend_repo: pagos-web
    vcs_host: https://github.com
    vcs_org: my-org
    confluence_space_key: PAG            # optional: its own space; otherwise the profile's or the top-level one
    profile: team                        # optional: its profile; otherwise the default
    deploy_checklist:                    # optional: replaces the global one
      - Run migrations
    backlog:                             # optional: tunes draco backlog scan
      backend:
        class_globs: ["app/**/Services/**/*.php"]   # classes that must have tests
        modules: ["app/Http/{modulo}/**"]           # {modulo}: the module's folder
      frontend:
        class_globs: ["src/app/**/*.service.ts"]
        modules: ["src/app/{modulo}/**"]
        # more options (since, exclude, max_lines…): draco help backlog

deploy_checklist:                        # «A considerar» of a new document
  - Back up the database

# Optional: profiles. With profiles, the default space comes from each one
default_profile: team
profiles:
  team:
    tracker: { provider: jira }
    docs:    { provider: confluence, space: DEV }
  local:
    tracker: { provider: jira }
    docs:    { provider: markdown, path: /home/your-user/documents/deployments }
    template: /home/your-user/templates/team   # folder with deploy/ and qa/

# Optional: only for the QA report
qa_email: qa@example.test                # the account that publishes the report
qa_report: { lider_tecnico: Ana, pmo: Luis, qa: Sofía }   # names in the report header (tech lead, PMO, QA)
qa_jira:
  project: OPS                           # default Jira project
  statuses: [Testing, Approved, Done]    # board columns from QA to the end
  testing_status: Testing                # opens the Kanban window
  sprint_name: "{module}_Sprint {sprint}"
  projects:                              # other Jira projects (optional)
    PAG: {}                              # uses the values above
    FAC: { statuses: [In Testing, Ready], testing_status: In Testing }
  fields:
    coding_errors: customfield_10001
    dev_returns: customfield_10002
    dev_status: customfield_10003
  review_prefixes: ["Revisión de Tarea"] # draco's default: review tasks start with "Revisión de Tarea" (task review)
  observation_marker: "Novedad::"

theme: ansi                              # see Settings > Tema
display_name: Sol                        # optional name in the local greeting
reduce_motion: false                     # freeze decorative animation
focus_mode: false                        # hide artwork, tips and weekly chart
hide_tips: false                         # hide just the home tips
```

Saving from draco rewrites the file, so comments written by hand are lost.

In `qa_jira`, the **statuses** are those of a task that has already moved to
QA: the QA one and the ones after it (in the example, `Testing`, `Approved`
and `Done`). The QA report only includes tasks in those statuses. Either the
Jira name or id works.

**You don't need to type them.** In Configuración › QA, while `qa_jira` is
incomplete, `enter` detects them from Jira. So do `d` (at any time) and
`draco qa setup`. It asks for the project key, reads its statuses and fields
from Jira, and shows a **summary**, by name, of what would be saved:

- **If `qa_jira` already had values**, it proposes those and `enter` saves.
- **The first time**, it suggests the Testing status and the done statuses,
  plus the PR status field, which is detected automatically. `enter` accepts
  those statuses and asks only for the two counters (errors and returns),
  picked by name.
- **`e` opens the lists** so you can change the statuses too. For example, to
  add an approval status that draco can't guess, because Jira classifies it
  the same as "In Progress".

The ids are what gets saved. For a project that isn't the default one, it is
added under `projects` with only what differs.

If QA works with more than one Jira project, `project` is the default one and
the others go under `projects`, with their key (the one in the board's URL).
Each one takes `statuses`, `testing_status` and `sprint_name` from the level
above, except those it defines itself. The fields (`fields`) belong to the
Jira instance and apply to all of them.

### Environment variables

| Variable | Effect |
|---|---|
| `ATLASSIAN_EMAIL`, `ATLASSIAN_TOKEN`, `ATLASSIAN_BASE_URL` | Win over the file. draco never copies them into the file |
| `CONFLUENCE_SPACE_KEY` | Replaces the top-level `confluence_space_key`, so it only has an effect without profiles. A project's space and `--space` win over it. Never copied into the file |
| `DRACO_NO_UPDATE_CHECK=1` | No new-version notice |
| `NO_COLOR=1` | No colors, in both modes |

---

## 4. Visual mode

`draco` with no arguments, in a terminal, opens visual mode. In a pipe or in
CI it shows the help. It works in Windows Terminal, PowerShell, Linux and
macOS; in the classic Windows console (`cmd`) it looks more limited.

The screens, by their on-screen name:

| On screen | In English |
|---|---|
| Inicio | Home |
| Generar documento (de despliegue) | Generate (deployment) document |
| Proyectos | Projects |
| Consolidado QA | QA report |
| Exportar página | Export page |
| Backlog técnico | Technical backlog |
| Configuración | Settings |
| Historial | History |

### The home screen

- On the left, the **menu**, with the logo on top. Each option has a number:
  `1` to `7` open that feature directly, without moving the cursor. From 96
  columns, each option has a line describing what it does.
- Under the menu (from 96 columns, if there is enough height),
  **Recientes** (recent): the last 10 deployment documents you published,
  with one tab per project. `tab` moves to that list: with `↑↓` you pick a
  document, the panel on the right shows its detail and `enter`, `u` and `e`
  open, update or export it, as in [History](#history-historial). `tab` goes
  back to the menu.
- On the right (from 96 columns), a **panel** with what the selected feature
  does, the screens it goes through and the same work in command mode. If the
  terminal is narrower, that text and the command go under the menu.
- From 120 columns, if there is enough height, under the panel come
  **Proyecto activo** (active project: paths, VCS and space) and **Tu
  configuración** (your configuration): `✓` for what is in order, `⚠` for
  what is missing (connection, projects, profile, `qa_jira` and `qa_report`)
  and `·` for optional settings left unset. It's a summary: the detail and
  the changes are in Configuración.
- If the terminal has 29 lines or more and at least 63 columns, the **logo**
  fills the header on every screen, with the version, the path, the profile
  and the project next to it. With less room it isn't shown in the frame (the
  home screen keeps its own).
- The logo follows your computer's local calendar, even when draco stays
  open overnight. In December it shows a tree and a holiday greeting, with
  a Christmas greeting on the 24th and 25th. Animated fireworks appear on
  December 26. The countdown shows days through the 30th and switches to
  hours, minutes and seconds on the 31st.
- At midnight on January 1, confetti and a New Year greeting replace the
  countdown. A welcome message follows on January 2–5, then a crown on
  Three Kings' Day (January 6). The usual logo returns on January 7.
  Compact mode shows just the seasonal text when it fits. Commands and
  generated documents stay unchanged.
- At the top, a header line: the version and the path you followed to get
  here (`Inicio › Proyectos`), and on the right the active project and its
  profile (the one Generate uses; QA and Export use the default one). If the
  terminal is narrow, the profile goes first, then the project and, finally,
  the first screens of the path. If there is a new version, the notice goes
  next to the version.
- At the bottom, the footer: the main keys for the current screen and
  `? más` (more).
- A success message above the footer disappears after five seconds.
  Warnings stay until the next result. After publishing, press `o` to open
  the document or `c` to ask your terminal to copy its URL or file path.
  Copy also works in History and Recientes. Your terminal must allow OSC 52.
  Draco cannot verify clipboard access.
- On wide screens with room below the detail panel, the weekly chart
  starts on Monday. Type `/resumen` on Home for a monthly chart of the
  current year. Both count the last publication of each deployment document
  in the local history (up to 200), across projects. Removed documents
  and QA reports aren't included.
- In Projects, `f` toggles a favorite. Starred projects appear first.
  Your default project stays the same.
- Preview remembers the scroll position of Files and Document separately.
  A percentage appears for long content when space allows.

### Keys on every screen

| Key | Action |
|---|---|
| `ctrl+c` | Exits draco, always |
| `ctrl+k` | Searches actions, settings, projects and recent documents by letters in order. `esc` returns to your work. Choosing a different workflow or project closes the current one and discards unsaved input. Opening a document keeps your place. Unavailable while publishing or deleting a document |
| `esc` | Goes back to the previous screen |
| `?` | Shows every key for the screen, including those the compact footer leaves out (press again to hide them) |
| `q` | Exits, from any screen while you aren't typing: in a form, a `/` search or the command bar, `q` is typed. It also doesn't exit while a document is being published or deleted (`ctrl+c` does). It's listed under `?` |
| `1`–`7` | On the home screen, opens that feature directly |
| `tab` | On the home screen, moves from the menu to Recientes and back |
| `enter` / `tab` / `shift+tab` | In a form: next field / next / previous. A multi-page form shows which page you are on at the top (`●○○  Página 1 de 3 · Jira`: page 1 of 3); if it doesn't fit in the terminal, it scrolls to the field you are on |

**Paste** (`ctrl+shift+v`, right click or your terminal's shortcut) works
anywhere you type: forms, the command bar, the `/` filters, the Commits
search and the Export path. If the pasted text has several lines, they are
joined into one.

### Command bar

On the home screen, `/` opens a line where you type a command as you would in
the terminal, with or without `draco`: `/g -i OPS-7 -b a1b2c3d`.

- As you type, it suggests commands, their flags (with a description) and the
  values your config knows: projects after `-p`, profiles after `--profile`
  (useful for copying the command: in visual mode, Generate uses the
  project's profile), `backend` or `frontend` after `-r`.
- `tab` completes the suggestion, `↑↓` picks it, `enter` runs it and `esc`
  closes the bar.
- **Running it opens the command's screen with the data filled in**, at the
  first step you need to review. `/g -i OPS-7 -b a1b2c3d` lands on Commits
  with that hash selected, and `esc` goes back to the form with what you
  typed.
- An unknown flag or a flag without a value is an error, as in the terminal.
  Flags that visual mode doesn't need (`--dry-run`, `--template`,
  `--profile`, `-o`…) are explained without opening anything.
- `/help` shows the general help and `/help g`, a command's help.

### Generate document (Generar documento)

1. **Task and project.** The profile is opened here: if a credential or a
   space is missing, it tells you before going on. From 96 columns, to the
   right of the form, **Lo que sigue** (what's next) shows the steps, the
   project's repos with their folder and the profile's destination (the space
   or the Markdown folder), and updates when you switch projects.
2. **Commits.** Shows a table with each repo's commits (hash, message,
   author, date and number of files), with the branch the clone is on. From
   96 columns, the **commit detail with its files** goes on the right, and
   below it **Seleccionados** (selected): the commits marked in both repos and
   the total number of files, counting each file once per repo. In narrow
   terminals the detail moves down and the table drops the author and the
   date when they don't fit.
   - **Suggested (`★`):** at the top come the commits from any branch whose
     message mentions the task (`OPS-7: …`, `[ops-7] …`; `OPS-70` doesn't
     count), searched across the whole history. Yours (by the clone's
     `user.email`) arrive already marked; other people's don't. If you came
     from the bar with `-b` or `-f`, only those hashes are marked.
   - **100 commits** are read; `↓` on the last row reads 100 more.
   - `/` **searches as you type**, in the hash (from its start), the message,
     the author, the email and the date. Several words must all match:
     `ana 2026-11 pagos`. `enter` keeps the filter and `esc` clears it. If
     nothing matches and there are more commits, `↓` reads 100 more and keeps
     searching.
   - **A hash in the search** (typed or pasted, 7 characters or more) is
     marked with `enter`; if it isn't among the commits read (for example,
     from another branch), it is added "by hand" and draco checks it when it
     reads its files. From a pasted `git log --oneline` line it keeps only
     the hash.
   - `m` shows **only yours**, by the clone's `user.email` (if the clone has
     none, it tells you: `git config user.email`).
   - `a` toggles between **the clone's branch and all branches** (local and
     remote); what is marked is kept.
   - The line under the list says what is active and how many of the commits
     read are visible:
     `/ buscar · m míos · a todas las ramas · 100 leídos` (search, mine, all
     branches, read).
   - `space` marks a commit (or removes one added by hand);
   - `tab` switches between backend and frontend;
   - `/`, `m` and `a` are listed under `?`;
   - `enter` continues.
3. **Prepare document.** Reads the task, checks whether a document already
   exists and reads the commits' files. If the document exists, it asks
   whether to update it, create another one or cancel. `esc` cancels the
   step.
4. **Preview** (Vista previa). The document is shown **rendered** (headings,
   tables, checkboxes and boxes as the team will see them), with a line
   saying what will happen: «Se creará un documento nuevo» (a new document
   will be created), or what is kept when updating. `m` toggles the Markdown
   exactly as it will be published, and `tab` switches between the document
   and the files (`m` is listed under `?`). `↑↓` and `pgup`/`pgdn` scroll. A
   line draco doesn't know how to render (with your own template, for
   example) is shown as is. Leaving this screen publishes nothing. When
   updating, if the current document lacks a section that is kept, it warns
   you and asks for `s` (sí, yes) to go on.
5. **Location** (Ubicación; only when creating). `/` filters the list and
   `enter` picks where to create the document. On the right (below, in
   narrow terminals), the **Resumen** (summary) says what will be created:
   the title, the destination, the new page next to the chosen one and the
   link that will be added to the task. Nothing is published yet.
6. **Publish** (Publicar). `enter` publishes. While it publishes, `esc` and
   `q` don't exit, so the document isn't left without its link in the task.
   When it finishes it shows the URL; if the Jira link failed, it says so.
   Then:
   - `n` opens **another document**: Generate with an empty task and the same
     project, so you can go on with the next task without going through the
     menu;
   - `enter` (or `esc`) goes back home.

From 96 columns, each step has the step line at the top
(`✓ Tarea › ✓ Commits › Vista previa › Ubicación › Publicar`: task, commits,
preview, location, publish), with `✓` on the ones you've done. In the QA
report, Location and Publish have their own.

What the team wrote by hand in «A considerar» is kept when updating.

### QA report (Consolidado QA)

1. **Sprint and module.** Without a sprint, Kanban mode: the tasks that moved
   to Testing in the last 10 business days. If `qa_jira` has several Jira
   projects, you first pick the project from a list; with only one, it
   doesn't ask.
2. **Evaluation.** Tasks are evaluated one after another and each row fills
   in as it arrives. `esc` cancels between tasks. In the `ERR`, `DEV`, `DOC`
   and `PR` columns, `✓` is a check that passes and `✗` one that fails. `?`
   means the query failed: it is never published as a failed check.
   - At the top, the **counters**: tasks, `✓ completas` (complete),
     `✗ con fallas` (with failures), `? sin verificar` (unverified: the
     document query failed and no other check failed) and `· por evaluar`
     (pending). A real failure never ends up as "unverified".
   - Each row has its **status** (`completa`, `con fallas`, `sin verificar`).
   - `↑↓` picks the task. From 96 columns, the **detail** of the selected one
     (what each check found, its review task, the observations and that
     task's warnings) goes below the table, next to the **report** (its title
     and what will happen when publishing). The detail says
     «con errores registrados» (errors logged) or «ninguno» (none): Jira
     gives yes or no, not how many. In narrow or short terminals, the detail
     goes below the table on one line.
3. `enter` opens the **preview**, rendered as in Generate (with `m` for the
   Markdown), and then **Location** and **Publish**, also as in Generate.

Only the `qa_email` account publishes the QA report. It's a guard against
mistakes, not a permission: the real permissions are Atlassian's. A report
with the same title is updated, and what was written by hand in
«Observación» (observation) and «Consideraciones» (considerations) is kept.

### Export page (Exportar página)

1. **Task and space or folder** (empty: the profile's; in Confluence without
   a space, all of them).
2. **Documents** that mention the task, newest first. `/` filters (the
   `/ filtrar` line is always visible); with only one, it goes on without
   asking. From 96 columns, the **detail** of the selected one goes to the
   right of the list: its title, its link and what `enter` will do.
3. **Text.** `↑↓` scrolls, and the field at the bottom has the path where it
   is saved (the current folder and a suggested name). `enter` saves; if the
   file exists, it asks for `s` to replace it.

### Technical backlog (Backlog técnico)

1. **Form:** project, repos, folder and, on the second page, period, modules
   and dependencies.
2. **Analysis**, repo by repo. `esc` cancels it, and a repo that fails
   doesn't stop the other.
3. **Findings** (Hallazgos):
   - `tab` switches repos;
   - `/` filters by text (the `/ filtrar` line is always visible);
   - the detail of the selected one appears beside it (from 96 columns, with
     the list taking 6/10 and the detail 4/10, down to the footer) or below;
   - `s` saves the full report as JSON.

It doesn't use the internet (except for the dependency check) or credentials.

### Projects (Proyectos)

Shows the list with a filter and the detail of the selected project. It opens
from the home screen or from Configuración. From 96 columns, the list (4/10)
and the detail (6/10) sit side by side down to the footer, and the
`/ filtrar` line is always visible; in a narrower terminal, the detail goes
beside or below, depending on the width.

| Key | Action |
|---|---|
| `enter` | Uses it in this session, with its profile, shown in the header (doesn't change the config) |
| `d` | Saves it as the default project |
| `n` | Creates a project |
| `e` | Edits the project (keeps the checklist and the rest of the backlog settings) |
| `x` | Deletes the project (asks for `s`) |
| `/` | Filters the list |

The footer shows `↑↓`, `enter`, `n`, `e` and `/`; `d` and `x` appear when you
press `?`. **Perfiles** (profiles) works the same way.

**Drafts.** If you leave «Nuevo proyecto» (new project) before finishing,
what you typed is saved as a **draft** (`borrador`) and isn't lost. This
happens with `esc`, with `ctrl+c` even if it closes draco, and also when you
save a project without paths. If you hadn't typed anything, nothing is saved.

- **In the list**, the draft appears after the projects, dimmed and marked
  `borrador`. The detail says what it is missing.
- **It can't be used** until it is complete: it doesn't show up in Generate
  or Backlog, and it can't be the default project.
- **`enter` (or `e`) resumes it** with everything you typed. Once saved
  complete, it becomes a project.
- **`x` deletes it.**

Configuración › Proyectos says how many unfinished drafts there are. Only new
projects are saved as drafts: if you leave while editing an existing one, it
stays as it was.

If you have two or more profiles, the form asks for the **project's
profile** («El perfil por defecto», the default profile, or one from the
list). It ends with an optional page for each repo with a path, **Backlog
técnico**: the classes that must have tests (`class_globs`) and the modules
(`modules`), separated by commas. Leaving it blank (`enter` on each field)
skips it. A badly written pattern is flagged right there and isn't saved. The
rest of the backlog settings (`since`, `exclude`, `max_lines`…) are edited in
the YAML and kept.

### Settings (Configuración)

At the top, what the deployment document needs; under **Opcional**
(optional), everything else. Without a configuration it starts as a wizard;
if it finds gtt's, it begins with **Importar de gtt** (see
[Coming from gtt?](#coming-from-gtt) in section 2).

From 96 columns, to the right of the list, the **detail** of the selected
section shows what your configuration has today: the account and URL from
Conexión (the token is never shown: only whether it is set), the projects,
the profiles with their destination, `qa_email`, `qa_jira` and `qa_report`
(with a warning if the header names are missing) and the themes with the
active one. `enter` opens the section.

| Section | What it contains |
|---|---|
| **Conexión** (Connection) | Email, token, URL and, without profiles, the Confluence space. When saving, it checks the account and offers to fix the email if it isn't the account's; if there are no projects, `enter` goes on to the first one. An empty token keeps the current one. If an `ATLASSIAN_*` or `CONFLUENCE_SPACE_KEY` variable wins over the file, it tells you |
| **Proyectos** (Projects) | The same Projects screen |
| **Perfiles** (Profiles; optional) | List with `d`, `n`, `e` and `x`, like Projects. Without profiles, it says what is used: Jira → Confluence with the space from Conexión |
| **QA** (optional) | While `qa_jira` is incomplete, `enter` **detects the statuses and fields from Jira** (like `draco qa setup`): a summary by name that is saved with `enter`, without typing ids; `e` opens the form. Once complete, `enter` opens the form and `d` detects again. The form has `qa_email`, the header names and `qa_jira`, over five pages. Lists are comma-separated. «Otros proyectos de Jira» (other Jira projects) are the keys of `qa_jira.projects`; each one's own statuses are written in `config.yaml` and the form keeps them. If something is missing, it shows every problem at once and doesn't save |
| **Tema** (Theme; optional) | `↑↓` previews each theme on the whole screen, `enter` saves and `esc` goes back to the previous one |

The default `ansi` theme uses your terminal palette. `alto-contraste` adds
bright colors and bold text. `mono` removes colors. Six additional themes
use custom accent colors on your terminal's background — `dragon-fire`,
`midnight`, `jade`, `frost`, `sakura` and `obsidian`. They work best on
dark backgrounds. `NO_COLOR` disables color output.

In **Configuración › Tema**, press `m` to toggle decorative motion,
`f` for focus mode and `t` for home tips. A filled circle means enabled.
Press `enter` to save all settings together or `esc` to cancel.
Focus mode hides the logo, seasonal decorations, tips and weekly chart.
Tips disappear for the rest of the session once you use their shortcut.
For a small surprise, try `/dragon` on Home.

### History (Historial)

The deployment documents you published with draco (from Generate or with
`draco g`), newest first. They are stored on your machine, in `history.json`
next to `config.yaml`, and can be viewed offline. A document updated several
times appears once, with the latest date. The QA report isn't included.

- On the left, the list: task, when (`hoy 11:00` today, `ayer 15:30`
  yesterday, `04/11`), whether it was created or updated, and the project.
  At the top, one tab per project (`[Todos]  facturacion  pagos`, where
  `Todos` is all): `←→` filters without leaving the screen. On the right, the
  detail of the selected one.
- `⚠ sin enlace` (no link): the task doesn't link to the document, so the QA
  report will mark it as undocumented. `u` updates it and links it again.

| Key | Action |
|---|---|
| `↑↓` | Pick a document |
| `←→` | Switch project (with two or more projects) |
| `enter` | Open it in the browser (a Markdown document, with its program). On WSL it uses `wslview` or `explorer.exe` |
| `u` | Update it: opens Generate with the task and its project; you pick the commits and draco offers to update the document |
| `e` | Export it to text |
| `x` | Delete it (see below) |

**Deleting a document** (`x`, also from Recientes): a screen says what will
happen and asks you to **type the task** (`OPS-7`) to confirm; `esc` goes back
without deleting.

- In Confluence the page goes to the space's **trash** and can be restored
  from there. A Markdown document is deleted from disk: there is no trash.
- The **link from the task** is removed, so the QA report doesn't count the
  task as documented. If it can't be removed, draco says so and you have to
  remove it by hand in the task.
- If the document no longer existed (someone deleted it in Confluence), the
  link is removed anyway and the entry leaves the history.
- Only what is in the history is deleted: what you published with draco. If
  the document's profile now publishes to another destination, nothing is
  deleted.

The same in command mode: `draco history` and `draco history rm` (below).

---

## 5. Command mode

For scripts, CI and anyone who already knows the commands. Flags accept
`-i OPS-7`, `-i=OPS-7` and `--issue OPS-7`. An unknown flag is an error,
never ignored.

| Exit code | Meaning |
|---|---|
| `0` | Success |
| `1` | Error |
| `2` | Incorrect usage (unknown flag, missing value) |

| Command | Purpose |
|---|---|
| `draco g`, `gen`, `generate` | Deployment document |
| `draco qa` | QA report |
| `draco f`, `fetch` | Export a document to text |
| `draco history`, `hist` | The deployment documents you published; `rm` deletes one |
| `draco backlog scan` | Technical debt |
| `draco init` | Initial setup |
| `draco project` | Projects: `list` (visual-mode drafts too, listed separately), `add`, `default`, `remove` (a draft too) |
| `draco profile` | Profiles: `list`, `add`, `default`, `remove` |
| `draco template` | Templates: `init`, `list`, `validate`, `preview` |
| `draco update` | Update draco |
| `draco version` | Installed version |

### Deployment document

```bash
draco g -i OPS-7 -b a1b2c3d -f e4f5a6b              # backend and frontend
draco g -i OPS-7 -b a1b2c3d,9f8e7d6                 # several commits
draco g -i OPS-7 -b a1b2c3d -p pagos --space DEV    # another project and space
draco g -i OPS-7 -b a1b2c3d --profile local         # to the profile's Markdown folder
draco g -i OPS-7 -b a1b2c3d --dry-run               # preview without publishing
```

At least one of `-b` or `-f` is required. The space comes from `--space`;
otherwise from the project; otherwise from the profile. With a Markdown
profile, the folder comes from `--space` or the profile: the project's space
is only for Confluence. If the document exists, it asks whether to update it.
The profile comes from `--profile`; otherwise from the project; otherwise
from the default profile.

### QA report

```bash
draco qa                          # asks for the sprint; Enter: Kanban (last 10 business days)
draco qa -s 12 -m Pagos           # Sprint 12 of the Pagos module
draco qa -s 12 -m Pagos --dry-run
draco qa -j PAG -s 12 -m Pagos    # from another Jira project in qa_jira
draco qa setup                    # sets up qa_jira by picking from Jira lists
draco qa setup -j PAG             # the one for another project
```

`draco qa setup` first shows the summary of what it would save. If it is
complete, «¿Guardar así?» (save like this?) saves it with Enter. If the
counters are missing, «¿Usar estos estados?» (use these statuses?) with Enter
asks only for those fields. With `n` it lists the statuses numbered (the
proposed ones marked with `*`) so you pick them by number.

It needs `qa_email` and `qa_jira` in the config (see section 3). With several
projects in `qa_jira` and no `-j`, it asks which one; Enter picks the
default. The Kanban title includes the project
(`Consolidado de Pruebas QA - OPS - 07/09 al 21/09/2026`), so Kanban reports
for two projects over the same period don't overwrite each other.

### Export

```bash
draco f -i OPS-7                  # opens the system's save dialog
draco f -i OPS-7 -o deployment.txt
draco f -i OPS-7 --space DEV
```

### History

```bash
draco history             # the last 10
draco history -p pagos    # only one project's
draco hist -n 30          # the last 30
draco history rm -i OPS-7 # deletes the OPS-7 document and its link
```

Each document with its task, date, whether it was created or updated, the
title and the address; `⚠` if it was left without a link from the task.
`draco g` adds it when publishing (never with `--dry-run`). If it can't save
it, the document is still published and draco tells you.

`draco history rm` (or `remove`) deletes like `x` in visual mode: it asks you
to type the task to confirm, and if the task has several documents in the
history, it asks which one. There is no flag to skip the confirmation.

### Technical backlog

```bash
draco backlog scan                          # the default project's repos
draco backlog scan -r frontend --since 30d  # only the frontend, last month
draco backlog scan -m pagos                 # only one module
draco backlog scan -l 0                     # every finding
draco backlog scan -o                       # saves the full report as JSON
draco backlog scan --path ~/repos/pagos-api # a folder that isn't a project
```

It detects:

- **hotspots:** files with many commits;
- **classes without tests:** requires `class_globs` in the project config
  (in visual mode, the Backlog técnico page of the project form);
- pending **TODO/FIXME/HACK**;
- **large files;**
- **vulnerable dependencies:** with `--deps`, uses the internet.

The optional per-repo configuration (`backlog:` inside the project) is in
`draco help backlog`.

---

## 6. Templates

The structure of the documents comes from editable templates. You can change
the checklist, the title or the whole document without recompiling.

```bash
draco template init deploy          # to .draco/templates/deploy in the current folder: run it in the backend repo
draco template init qa --user       # to ~/.config/draco/templates/qa, for all your repos
draco template list                 # which folders are searched and which one is in use
draco template validate             # fills it with sample data and warns if anything is missing
draco template preview qa           # shows the result with sample data
```

The first folder that exists wins:

1. `--template`, or the profile's templates folder;
2. the repo's `.draco/templates/<type>`: for `deploy`, the project's backend
   (`backend_path`); for `qa`, the current folder;
3. `~/.config/draco/templates/<type>`.

The built-in template is the base: a folder only replaces what it contains.

If you change the deployment template's `prefix` (the fixed start of every
title), the QA report still recognizes it: it looks for the document link
with the prefix of every template your configuration can use (each
project's, with its profile and its repo) and with the original one, so
documents published before the change count too.

Templates are Markdown. For what Markdown can't express and Confluence can,
there are three conventions (they aren't visible in a Markdown destination):

| To | Write | In Confluence |
|---|---|---|
| Set the column widths | `<!-- draco:tabla anchos=63,697 -->` right before the table (optional: `ancho=1800`, `layout=full-width`) | Columns with those widths, as in gtt |
| Bullets inside a cell | Each line starting with `- `, separated by `<br>`: `- {{join .Files "<br>- "}}` | Bulleted list |
| A block inside a box | `<!-- draco:recuadro -->` right before the block | One-cell table with the block inside |

The directive names are Spanish: `tabla` (table), `anchos` (widths), `ancho`
(width), `recuadro` (box). A badly written `draco:` comment is published as
text, so you can see it and fix it.

---

## 7. Troubleshooting

| Message | What to do |
|---|---|
| «configuración incompleta de Atlassian. Corre: draco init» (incomplete Atlassian configuration) | The email, token or URL is missing: fill in Configuración › Conexión or run `draco init` |
| «No se pudo validar las credenciales» (couldn't validate the credentials) | Check the email, the token (that it hasn't expired) and that the URL starts with `https://` |
| «Confluence space key no configurado» (space key not set) | Without profiles, set the space in Configuración › Conexión; with profiles, in the profile (`docs.space`). When generating, the project's space (Proyectos, `e`) or `--space` also work; in `draco qa`, `--space` or the profile's |
| «este comando está pensado para la cuenta de QA y no coincide con la tuya» (this command is meant for the QA account and yours doesn't match) | You signed in with another account. If it's your turn to publish, adjust `qa_email` in Configuración › QA |
| «no se encontraron documentos de despliegue previos» (no previous deployment documents found), or «ningún consolidado QA previo» (no previous QA report) | draco creates each document next to a previous one of the same type in the space. The first time, create one by hand in Confluence as a reference, or use a profile with a Markdown folder |
| «configuración de QA incompleta» (incomplete QA configuration) or «falta la sección 'qa_jira'» (the 'qa_jira' section is missing) | Run `draco qa setup` (or `d` in Configuración › QA) to pick statuses and fields from Jira; the form lists everything that is missing |
| «proyecto 'x' no encontrado» (project 'x' not found) | Check the name with `draco project list` |
| «flag desconocido» (unknown flag) | Check `draco help <command>`. In the bar, the suggestions show the valid flags |
| `draco` isn't found after installing | Open a new terminal: the PATH is updated there. On Linux and macOS, also `source ~/.bashrc` (or `~/.zshrc` with zsh) |
| «el SHA-256 … no coincide» (the SHA-256 … doesn't match) when installing or updating | The download is incomplete or altered. Try again; if it happens again, open an issue |
| The TUI shows odd characters | Use Windows Terminal instead of `cmd`, with a font that supports Unicode. If the problem is the colors, try the `mono` theme or `NO_COLOR=1` |

To report a bug: [the repo's issues](https://github.com/kaelence-01/draco-hq/issues).
Include the version (`draco version`), the command or screen and the message.
**Never paste your token** or your company's data.

---

## 8. Uninstall

1. Delete the executable:
   - Windows: `%LOCALAPPDATA%\Programs\draco`;
   - Linux and macOS: `~/.local/bin/draco`.
2. Remove that folder from the PATH:
   - Windows: Settings › your user's environment variables;
   - Linux and macOS: the line under `# draco` in `~/.bashrc` or `~/.zshrc`.
3. If you won't use it anymore, delete `~/.config/draco/`, which holds your
   configuration, your token, your own templates and the document history.
