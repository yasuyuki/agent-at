# agent-at

Run an installed, authenticated coding agent once at a local time. The timer needs no
external runtime. Windows 10/11 x64 is the primary target; Linux and macOS binaries are also available. [日本語](README.ja.md)

**v0.4.0** — one-time reservations on Windows, Linux and macOS, including
signed-out execution on Windows, plus minimal wake requests for Codex and Claude Code.
Download platform binaries, source and SHA-256 checksums from the
[release page](https://github.com/yasuyuki/agent-at/releases/tag/v0.4.0).
Windows x64 uses `dist/agent-at.exe`; Linux x64 and macOS Intel/Apple Silicon
archives contain `dist/agent-at`. Extract the archive before use and keep its
location stable while reservations exist. macOS binaries are not Developer ID signed or notarized; CI runs scheduled jobs on an Intel Mac; Apple Silicon and Keychain access remain unverified.

The earlier `codex-at` preview remains available in the release history.

For the earlier Codex build, Windows 11 native automated tests and five basic
interactive steps passed.
One harmless shell escalation was automatically reviewed and allowed in headless
mode. The user confirmed Windows 10 task execution and saved-file results on
2026-09-10, but reported unreadable Japanese console output. Actual sleep/resume,
Ctrl+C, automatic console closing and
other scenarios remain unverified. See [verification](docs/VERIFICATION.md) for
the exact tested scope and remaining checks. Real Claude headless scheduled
execution and same-session resume passed on Linux; Claude interactive and
Windows desktop behavior remain unverified.

## Keep a reservation after closing the terminal (v0.3.0)

The implementation for [Issue #3](https://github.com/yasuyuki/agent-at/issues/3)
adds `--persist`, `--list`, and `--remove`, available in v0.3.0. CI runs real jobs in each operating system's own scheduler; reboot and lock-screen checks remain pending.
See [verification](docs/VERIFICATION.md#persistent-jobs--issue-3).

```powershell
.\dist\agent-at.exe --persist --wake --at 05:00
.\dist\agent-at.exe --persist --wake --agent claude --at 05:00
.\dist\agent-at.exe --persist --at 23:30 --prompt-file .\request.txt
.\dist\agent-at.exe --persist --at 23:30 --resume SESSION_ID
.\dist\agent-at.exe --list
.\dist\agent-at.exe --remove JOB_ID
```

Registration saves a one-time Windows Task Scheduler task and exits. After a
successful registration you may close all terminals; there is no waiting
agent-at process. The PC must be on and awake, with the **same user signed in**
at the scheduled time. A locked screen is supported; being powered on without
sign-in is insufficient. Reservations survive a PC restart if the user signs
in before the time.
There is no catch-up after power-off, sleep or sign-out, no wake-from-sleep,
repeat trigger or automatic retry. `--at` is required even with resume; the
resolved date, seconds and UTC offset are saved once. If the time passes during
registration, agent-at reports the retained state instead of claiming success.

Persist is always **headless**. `--headless` is allowed; `--headless=false`,
`--new-console=true` and `--close-on-exit=true` are errors. Normal/resume
requests keep their usual settings and approval policy; wake retains its
minimal policy, execution timeout and clean CLI default model when omitted.
`--list` and `--remove` are exclusive with reservation flags and do not resolve
an installed agent or inspect authentication. Foreground timers are unchanged.
Linux uses its own systemd user manager, including inside WSL if available;
there is no bridge to Windows Task Scheduler.

The registration output gives a job ID, task name, resolved time, agent/model
policy and private data directory. Exit 0 means **registered**, not that a model
request succeeded. Ctrl+C after registration does not cancel the OS task.
Use `--list` for reservation/start/result state and missing or inconsistent OS
registration. `--remove JOB_ID` cancels an unstarted job or deletes a finished
job's payload, results and logs; it refuses active execution. An OS deletion
failure retains data and a local cancellation record, so a pending request
cannot start; retry removal after resolving the reported OS error.

Requests and `stdout.log`, `stderr.log`, `started.json`, `result.json` are kept
under the user's Windows LocalAppData known folder, `agent-at\jobs\JOB_ID`,
until removal. The protected DACL limits access to that user; prompts and logs
may contain sensitive data. Do not publish them unfiltered. A start record
without a result means **started / result unknown**, even after a crash; it is
never automatically resent. This is not exactly-once model-service acceptance,
and does not control the CLI's internal network retries.

Builds after v0.4.0 add `session_id` to `result.json`, so you can open the
conversation a job created or continue it with `--resume`. For Claude it is the
ID agent-at passed with `--session-id`, or the one given to `--resume`; for Codex
it is the ID in the header of `stderr.log`. A failed run can carry an ID whose
conversation the CLI never saved. The field is absent for wake requests, which
save no conversation, when the CLI could not be started, and when Codex printed
no ID.

Prompt-file content is frozen at registration. Keep agent-at, the selected
CLI and required working/additional directories at their original absolute
paths until execution. There is no executable self-copy. Only PATH and
authentication/configuration home paths are saved (HOME, USERPROFILE,
CODEX_HOME, CLAUDE_CONFIG_DIR, ANTHROPIC_CONFIG_DIR, XDG_CONFIG_HOME, APPDATA).
Relative entries are resolved when registering; npm `.cmd` shims still need
Node on the saved PATH. Other variables come from the OS execution environment,
including proxy/CA requirements. Terminal-only secret variables are not
supported, copied or restored. Credentials are read from their original homes
at execution; expired/unsupported wake authentication fails without login or
an API/provider fallback. The default logon mode needs no Windows
password, elevation or new service; Task Scheduler permission and working CLI
authentication/network access are prerequisites. Unsupported saved schemas are preserved and rejected.

### Signed-out execution on Windows (v0.4.0)

```powershell
.\dist\agent-at.exe --persist --logon password --at 23:30 --prompt-file .\request.txt
```

`--logon password` registers the same job to run in a **non-interactive session**,
so the scheduled time may arrive while this account is signed out: after a
maintenance restart that stops at the sign-in screen, for example. `--logon
interactive` is the default and keeps the behaviour above unchanged.

Registration prompts once on the console for this Windows account's password.
That is the only accepted source; a flag, file, environment variable or
redirected input is refused, so the credential never reaches a command line or a
shell history. Task Scheduler stores it, agent-at does not: it is absent from
the job record, the logs and every error message. Administrator rights,
elevation and a new service are still not required, but the account needs the
Windows right **Log on as a batch job**. Registration performs that logon once
before saving anything, so a missing right or a wrong password is reported
immediately. A Windows Hello PIN is not the account password.

**Changing the Windows password afterwards disables saved password-logon tasks
silently.** That failure happens before agent-at starts, so no job record, log
or result explains it; `--list` keeps showing a reserved job. Re-register
affected jobs after a password change.

Nothing else about the contract changes: least privilege, always headless, one
time trigger, no catch-up, no wake-from-sleep, no repeat and no retry. `--list`
marks these jobs as `password logon`. Linux and macOS reject `--logon password`;
a systemd user manager needs its own lingering configuration instead.
Why a stored password: [ADR 0001](docs/adr/0001-password-logon-for-signed-out-jobs.md).

## Linux and macOS persistent reservations (v0.3.0)

[Linux #5](https://github.com/yasuyuki/agent-at/issues/5) and
[macOS #6](https://github.com/yasuyuki/agent-at/issues/6) extend the same CLI:

```sh
agent-at --persist --wake --agent claude --at 05:00
agent-at --persist --at 23:30 --prompt-file request.txt
agent-at --persist --at 23:30 --resume SESSION_ID
agent-at --list
agent-at --remove JOB_ID
```

Normal requests, resume, wake timeout, private logs/results and public removal
reuse the common runner. These features are not in the v0.2.0 release.

**Linux:** persistent systemd user `.timer` and `.service` files. Registration
requires an available `systemctl --user` manager. Timer files survive reboot;
execution needs that manager running at the scheduled time (normally after
sign-in). Closing terminals or locking the screen does not itself stop it.
No system service, root privileges, automatic linger, wake-from-sleep, custom
daemon or retry is installed. `Persistent=false` avoids catch-up after manager
inactivity, but a calendar timer can fire after a running machine resumes from
suspend or its clock moves forward. This differs from Windows.

**macOS:** per-user LaunchAgents require the user's GUI login domain. Plists
survive reboot and are loaded at GUI sign-in. SSH-only sessions without that
domain cannot register. `launchd` calendar events have minute precision and no
year field: the helper checks the saved absolute date and only waits the
remaining seconds when activated within the target minute. Activation after
the due time in the saved calendar year can catch up (including login/resume);
a later calendar year is missed. Start records prevent repeated model requests
from login or annual calendar activations. Keep the system timezone unchanged
until the job runs: launchd cannot bind the trigger to the saved offset.
No LaunchDaemon, root privileges or automatic login is configured.

Keep agent-at and the selected CLI at their saved absolute paths, and keep
work directories and existing authentication accessible. Scheduler registration
is not a model-success check. Native Linux and macOS acceptance is reported
separately in [verification](docs/VERIFICATION.md); compilation is not proof
of login, reboot, screen-lock or real-model execution.

## One minimal request at a scheduled time (v0.3.0)

```powershell
.\dist\agent-at.exe --wake --at 05:00
.\dist\agent-at.exe --wake --agent claude --at 05:00 --wake-text "ready"
```

Wake always runs headless in a private temporary working directory. It sends one
JSON-delimited literal request on stdin, default `ok`, then exits. `--wake-text`
accepts one nonblank UTF-8 line, including quotes, Japanese and shell characters.
`--wake-timeout 2m` is the default positive execution limit; waiting is excluded.
Keep the timer open. It neither wakes a sleeping PC nor creates an OS task.
After sleep or a clock change, the existing timer fires once when overdue and
reports the actual launch time.

**Wake skips normal user/project settings.** Without `--model`, it uses the clean
CLI default, which can differ from your normal model. To target a particular
model's allowance, specify `--model MODEL`. There is no automatic model change,
retry, quota polling or rescheduling. Even a minimal request consumes usage.
Completion does not prove a five-hour/weekly allowance started, reset or moved;
a timeout after sending does not prove zero consumption.

Use installed vendor CLIs with their existing subscription authentication.
Wake's policy targets Codex **0.179.0** and Claude Code **2.1.355**; older versions
missing these flags fail without falling back to normal settings. Codex uses
`--ignore-user-config`, read-only sandbox, approval `never`, disabled subagents,
optional tools, hooks, memory, plugins/Apps, web search, skill catalog injection and bundled
skills. Claude uses safe mode, empty setting sources/tools and one turn.
Claude also disables nonessential traffic, including session-title inference.
Both replace the development instructions with a short fixed instruction and
select low effort on the same model. A model that rejects low effort fails
without retry. Normal tasks and resume retain their existing model/approval
behaviour.

Authentication homes, proxy/CA and mandatory management policy are retained.
Wake removes API/provider and normal-model environment overrides from the
child only. Windows/Linux verify existing subscription file credentials.
On macOS, Claude uses `auth status --json` metadata and accepts only first-party
Claude.ai subscriptions; Codex checks existing ChatGPT file credentials first,
or uses `login status` with the native `keyring` store when no auth file exists.
The validated store is also used by the actual wake request. API/provider or
unreadable/invalid file credentials never fall back to Keychain. Unknown status
output fails closed. These status commands use the selected CLI and wake timeout;
they do not send a model prompt. Their output is never printed or saved.
Unattended Keychain access and native macOS status behavior remain unverified.
No credentials are copied/moved, login initiated or persistent setting changed.
The vendor CLI may refresh credentials or update its own metadata cache.


Authentication, mandatory policy/hooks and internal initialization can remain.
Local discovery and context injection are different: Codex can still inspect
user skill roots even with its catalog disabled. See [verification](docs/VERIFICATION.md)
for measured residual discovery and the limits of the live observations.

Wake rejects `--resume`, prompts, `--prompt-file`, explicit `--cd`/`--add-dir`,
`--headless=false`, `--new-console=true` and `--close-on-exit=true`.
`--headless` and `--no-auto-approve` are redundant and allowed; wake never adds
normal automatic approval. `--wake-text`/`--wake-timeout` without wake are errors.
Input errors return 2, launch/authentication failures 1, timeout 124, cancellation
130; normal completion returns the child exit code. Ctrl+C remains active after
launch. Cleanup terminates only this wake's process group/job and removes its
temporary directory after the child exits. Forced supervisor termination or OS
shutdown can leave temporary files; Unix children that deliberately detach from
the process group are outside that group.

Wake is included in v0.3.0; the older v0.2.0 ZIP predates this feature.

## Use

Run `dist\agent-at.exe` in PowerShell from the project directory:

```powershell
.\dist\agent-at.exe --at 23:30 -- "Review the current changes"
```

For a multiline or long request, save a UTF-8 file and use:

```powershell
$timerArgs = @(
  '--agent', 'claude'
  '--at', '23:30:15'
  '--cd', 'C:\Projects\my project'
  '--prompt-file', '.\request.txt'
)
.\dist\agent-at.exe @timerArgs
```

For a particular date, use `--at 2027-01-15T23:30`. Select the runner with
`--agent codex` or `--agent claude`; Codex is the default. For headless execution,
add `--headless` before the prompt. On Linux/macOS use `./agent-at` instead of the
Windows executable. Interactive mode uses the current terminal on those OSes.

| Option | Meaning |
| --- | --- |
| `--at TIME` | Required for new tasks; optional with `--resume`. `HH:mm[:ss]` or `YYYY-MM-DDTHH:mm[:ss]`, local time |
| `"prompt"` / `--prompt-file FILE` | Exactly one for new tasks; unavailable with `--resume`; put the single prompt argument after all options |
| `--cd DIR` | Working directory; default is the directory where the timer was started |
| `--add-dir DIR` | Additional directory; repeatable |
| `--agent codex\|claude` | Runner to start; default `codex` |
| `--model MODEL` | Pass a model selection when specified; otherwise the selected agent chooses or inherits it |
| `--agent-path PATH` | Executable to run; default resolves the selected agent from PATH at reservation time |
| `--no-auto-approve` | Omit the runner's default automatic approval option and inherit configuration |
| `--headless` | Run headless mode; send the prompt on stdin (`--print` for Claude) |
| `--resume ID` | Resume a saved session and send exactly `resume`; immediately unless `--at` is specified |
| `--new-console` | Open a separate Windows console; default uses the caller's terminal |
| `--close-on-exit` | Close the Windows dedicated console after the agent exits |
| `--help` | Show English help |

Migration from the preview: use `--agent-path` instead of `--codex`, and
`--no-auto-approve` instead of `--no-approve-for-me`. The old names are not
aliases. The repository is [yasuyuki/agent-at](https://github.com/yasuyuki/agent-at);
current binaries and the Go module are also named `agent-at`.

To resume a task stopped by a usage limit, use its full session ID (the hash
shown by the selected agent), under the same account and agent home that saved it:

```powershell
$sessionId = Read-Host 'Agent session ID'
.\dist\agent-at.exe --resume $sessionId
```

To resume a Claude session, select Claude explicitly:

```powershell
$sessionId = Read-Host 'Claude session ID'
.\dist\agent-at.exe --agent claude --resume $sessionId
```

Add `--at 23:30` to wait for a limit reset, or `--headless` for headless resume.
No new prompt is needed or accepted: the message is exactly `resume`, including
with Windows `.cmd` shims. The ID is passed directly to the selected agent; this
timer has no separate job database and does not recover missing session history
or bypass a usage limit. `--cd` retains its usual current-directory default;
for Claude it sets the process working directory. Run from the original project
or supply that project's directory explicitly.

Time-only input selects the next occurrence (an equal/past clock time means
tomorrow). A full date must be in the future. Invalid dates and local times
that do not exist or are ambiguous at clock transitions are rejected.
The selected instant, paths, executable and prompt contents are fixed before
waiting. Files accept UTF-8 with or without a BOM; whitespace-only prompts,
invalid UTF-8, NUL and missing files/directories are rejected.
For Windows `.cmd` shims, paths and model names cannot contain double quotes or line breaks.

Leave the timer running. Ctrl+C cancels while waiting (exit 130). Nothing is
saved as a scheduled task. The timer neither wakes the computer nor survives
termination/restart. After resume it checks the wall clock and launches once if
overdue, normally within one second. System clock changes affect when the fixed
instant is reached; later time-zone changes do not reinterpret the reservation.
Each timer is independent. There are no retries or recurring schedules.

## Agent prerequisites and process lifetime

Install and authenticate the selected agent for the account that runs the timer.
Its runtime and network requirements still apply; for example, an npm `.cmd`
shim may need Node.js. Read the [official Codex CLI reference](https://developers.openai.com/codex/cli/reference)
or [Claude Code CLI reference](https://code.claude.com/docs/en/cli-reference) for
the installed agent's requirements. Unsupported options fail visibly. The timer
does not switch to another approval or sandbox policy to recover.

Codex is started with `--approve-for-me` by default and `--no-alt-screen` in
interactive mode. Claude is started with `--permission-mode auto` by default and
uses its default renderer. `--no-auto-approve` omits the selected agent's default
approval option, so the agent inherits its configuration. The timer has no bypass
fallback. You can continue an interactive conversation after the initial prompt.
Interactive Claude receives the initial prompt as its command-line argument;
headless Claude uses `--print` and receives the prompt on stdin, without a `-`
prompt argument. `--add-dir` is supported for both agents.

Interactive mode uses the caller's terminal on every OS. On Windows this
preserves the console or Windows Terminal tab opened from PowerShell/cmd; it does
not start a new shell or guess its executable from parent processes. The timer
waits for the selected agent and returns its exit code.

For an attached Windows console, the timer temporarily selects UTF-8 input and
output code pages before starting the selected agent and restores the previous values when
the agent exits. Redirected streams are left unchanged. This corrects the legacy
code-page mismatch; visible Japanese glyphs still require a suitable console font.

Use `--new-console` to select the previous dedicated-window behavior on Windows.
That window stays open after the selected agent exits until a key is pressed, unless
`--close-on-exit` is set. The parent timer exits after process creation is
acknowledged; zero then means only that launch succeeded, not authentication or
task completion. With a `.cmd` shim this acknowledges the command interpreter.
Later errors remain in the dedicated console.

Headless mode inherits stdout/stderr and returns the selected agent's exit code.
`--new-console` has no effect in headless mode or on Linux/macOS.
`--close-on-exit` only affects a dedicated Windows console; the caller's terminal
is never closed. Input errors use exit 2; launch errors use exit 1.

Native Windows `.exe` files run directly. Trusted `.cmd` shims run through the
Windows system `cmd.exe`, with delayed expansion disabled and arguments passed
as quoted environment values. A shim must forward arguments without `CALL` or
re-evaluating them as shell code (the standard npm `%*` forwarding pattern).
Other Windows script types are not accepted. No generated launch script or
private environment manager is needed.

New-task interactive `.cmd` prompts and interactive prompts too large for the Windows
command-line budget use a private, unique system-temporary directory containing
`prompt.txt`. Windows creates it with a protected current-user DACL and does not
inherit additional permissions from TEMP. The original UTF-8 contents are preserved. The selected agent receives an
instruction to read that file, and the directory is added using `--add-dir`.
This is a file-reading instruction, not a native prompt-file attachment; actual
model compliance is a separate acceptance check. That directory is writable
under the selected agent's additional-directory semantics. It is deleted when the agent exits,
before the console waits for a key. Headless prompts always use stdin.
Normal startup failures clean up too. Forced termination, shutdown, or a file
held open by another process can leave `agent-at-*` directories in the system
temporary location; they contain the request text. Do not remove one while its
selected agent session is still running.

## Build and test

Use Go from the [official distribution](https://go.dev/dl/).
The official stable download API returned **Go 1.27.1 on 2026-09-08**;
the build toolchain archive was SHA-256 checked against that API.
No C compiler or third-party Go dependency is needed. Time-zone data is embedded.
The unsigned Windows x64 executable is at `dist/agent-at.exe`, with
`dist/SHA256SUMS` for integrity checking.

From the repository root in PowerShell on Windows:

```powershell
go test ./...
go vet ./...
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -trimpath -buildvcs=false -o dist/agent-at.exe .
```

From the repository root in a POSIX shell:

```sh
go test -race ./...
go vet ./...
CGO_ENABLED=0 go build -trimpath -o agent-at .
```

Cross-build Windows from a POSIX shell:

```sh
export CGO_ENABLED=0 GOOS=windows GOARCH=amd64
go vet ./...
go test -c -o agent-at-windows.test.exe .
go build -trimpath -buildvcs=false -o dist/agent-at.exe .
```

Compiling the Windows tests is not running them. Follow the Windows matrix in
[verification](docs/VERIFICATION.md) before claiming acceptance. The tests use
fake agent processes; they do not authenticate or call an AI service.

MIT licensed. The executable includes Go runtime/standard-library code; its
[license notice](docs/GO-LICENSE.txt) is included in the distribution.
This project is not an official OpenAI or Anthropic product.
