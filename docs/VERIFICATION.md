# Verification and remaining acceptance

## v0.5.0 release — 2026-12-25

The user requested publication. The executables are built and packaged as in
v0.4.0, and the release commit passed the full CI workflow before it was tagged.
The only behavior change is `session_id` in `result.json`
([Issue #8](https://github.com/yasuyuki/agent-at/issues/8)).

It was checked on Windows 11 with real jobs in Task Scheduler, Claude Code
2.1.355 and Codex 0.179.0. The recorded ID matched the conversation the CLI had
saved, and a second job with `--resume` and that ID continued it. The same check
failed with v0.3.0, which records no ID. The steps are in
[verify-agent-at](https://github.com/yasuyuki/agent-rules/blob/main/skills/verify-agent-at/SKILL.md).
Session IDs from the real CLIs were not checked on Linux or macOS.

## v0.4.0 release — 2026-12-25

The user requested publication after reviewing the results and limits below. The
executables are built with Go 1.27.1, `CGO_ENABLED=0`, `-trimpath
-buildvcs=false`, and packaged as in v0.3.0. The release commit passed the full
CI workflow before it was tagged. The Windows executable from the published ZIP
was started; the other binaries were not run after packaging. Unsigned and
not-notarized status is unchanged.

## v0.3.0 release — 2026-09-16

The user explicitly requested v0.3.0 after reviewing the native limitations.
Wake PR #2, Windows persistence PR #4 and Linux/macOS PR #7 were integrated
through their registered dependency chain into main. Historical no-release and
no-merge statements below describe their original development scopes; they do
not describe this release. Native acceptance gaps remain open in Issues #1/#3/#5/#6.

The release packages Windows x64, Linux x64, macOS Intel and Apple Silicon
executables built with Go 1.27.1, `CGO_ENABLED=0`, `-trimpath -buildvcs=false`.
The tracked `dist/agent-at.exe` and `dist/SHA256SUMS` are refreshed. Every platform
archive contains its executable, executable checksum, README translations,
release/verification notes and license notices. `agent-at-source.zip` is a Git
archive of the exact release commit. The asset `SOURCE-COMMIT.txt` identifies
that commit; top-level `SHA256SUMS` covers the platform/source archives and
source-commit record. Archive integrity, source correspondence and public
re-download checks are recorded in the release result on Issue #5.

Release checks: full Linux tests/race/vet; Windows amd64 and Darwin amd64/arm64
vet/test cross-compilation; four application builds. Native Linux timed execution
is unavailable in this isolated user-manager environment. Mac native scheduling,
Keychain and GUI behavior remain unverified; the user explicitly accepted the
absence of Mac testing. Windows native results apply to the accepted `f9d96de`
ancestor as recorded in Issue #3, not a new native run of the release binary.
No owner reboot/logoff/lock, new authentication or real model request is performed
for publication. Windows is unsigned; Mac binaries are not Developer ID signed
or notarized. Publishing does not close the remaining native acceptance issues.


## Linux and macOS persistence / Issues #5 and #6

Contracts/results: [Linux #5](https://github.com/yasuyuki/agent-at/issues/5),
[macOS #6](https://github.com/yasuyuki/agent-at/issues/6). This dependent candidate
starts at Windows `f9d96deb3fb112c21100dcc77151812739352e0c` (PR #4);
main integration and release are not included.

### Implemented and host-verified

- Linux: persistent systemd user unit pair, read-back with exact owned files,
  loaded paths/no drop-ins, literal path escaping, standard `/usr/bin/env --`
  for launcher paths systemd cannot accept as its first executable, no runtime
  cap for normal tasks, and public removal including disabled/partial units.
- macOS: private LaunchAgent plist, GUI UID domain only, literal argv array,
  saved calendar-year/minute/seconds dispatch guard, common once-only store.
  Exact private plist validation plus successful `launchctl print` is the
  read-back evidence; diagnostic print is **not** parsed as a complete live
  configuration proof. Ambiguous/missing registrations retain data for review.
- Unix execution waits for the registration lock; management remains
  nonblocking and rejects active execution. Common result/log and wake runner
  tests cover normal/resume, timeout, duplicate prevention and descendant cleanup.
- macOS wake: Claude subscription metadata via safe-mode/empty-setting-source
  `auth status --json`; Codex existing ChatGPT file auth or explicit native
  `keyring` status propagated into request argv. Invalid/API file auth never
  falls back. Status output is private, bounded, fail-closed and uses the existing
  wake timeout/process-group cleanup. Unknown versions/status schemas fail closed.

Host: isolated Linux amd64, existing Go 1.27.1. `go test ./...`, `go vet ./...`,
`go test -race ./...` passed. Windows amd64 and Darwin amd64/arm64 vet,
test cross-compilation and application builds passed. Offline
`systemd-analyze verify --user` passed using disposable unit/runtime directories;
this does not start a user manager or prove timed execution.

The existing Claude 2.1.268 CLI accepted global
`--safe-mode --setting-sources '' auth status --json` against an isolated
synthetic settings directory. Its fake `apiKeyHelper` marker was not created;
status reported no login. Without those flags it reported `api_key_helper`.
No real credential or model request was used in this check. Codex 0.154.0
supports the `keyring` configuration value; its login-status command does not
support `--ignore-user-config` (the actual exec request retains that flag).

### Native acceptance still outstanding

`AGENT_AT_PERSIST_NATIVE=1 go test -run '^TestPersistentUnixSchedulerNative$' -v .`
was attempted on Linux and stopped **before any registration**, because the
user bus/runtime directory is unavailable. No native fixture jobs were created.
The same opt-in test is available on macOS. It builds a disposable fake CLI,
checks process-exit-only timed execution, once-only marker, logs/exit result,
public removal and absence of private job data; failed fixtures are retained.

Native systemd execution, all-terminal closure, reboot/login/lock/suspend,
macOS bootstrap/bootout and unattended Keychain/real wake remain **unverified**.
The user explicitly accepts unavailable Mac testing; this is implementation
coverage, not native acceptance. Linux user-manager repair, crossing isolation,
real login/auth changes, reboot/logoff and operational recurring tasks are not
performed. README documents Linux suspend catch-up and macOS calendar/year,
login catch-up and timezone limitations.

State uses `$HOME/.local/state/agent-at/jobs` (Linux) or
`$HOME/Library/Application Support/agent-at/jobs` (macOS). Scheduler files use
`$HOME/.config/systemd/user` or `$HOME/Library/LaunchAgents`; XDG overrides do not
move these stores. HOME is fixed in the scheduled action. Owner/non-writable
parents and private job files are required; symlinks are refused. Preserve these
paths and executable/CLI/work paths while reservations exist.

Primary platform references: [systemd timer manual](https://github.com/systemd/systemd/blob/main/man/systemd.timer.xml),
[Apple LaunchAgents](https://developer.apple.com/library/archive/documentation/MacOSX/Conceptual/BPSystemStartup/Chapters/CreatingLaunchdJobs.html).


## Wake on Codex 0.179.0 and Claude Code 2.1.355 — 2026-12-25

One real request per run on Windows, with existing subscription file
authentication and clean CLI default models.

| Observation | Codex, earlier policy | Codex, current policy | Claude |
| --- | --- | --- | --- |
| Path | `TestWakeLive` | `--persist --wake` through Task Scheduler | `TestWakeLive` |
| Model | gpt-6.3-astra | gpt-6.3-astra | claude-opus-5-6 |
| Reply / exit | `ok` / 0 | `ok` / 0 | `ok` / 0 |
| Launch to exit | 4.114 s | 4.390 s | 1.32 s |
| Tokens | 13682 input + 5 output, none cached | 8322 "tokens used" | 666 input + 4 output |

The Codex counters come from different output modes: the "tokens used" line may
leave out cached input, so the request size below is the like-for-like measure.

Codex 0.179.0 kept subagent instructions and tools despite
`features.multi_agent=false`, and added image, sleep, permission and environment
context. `TestWakeCodexWire` runs the installed CLI with the real wake arguments
against a loopback server and an empty home, and reads the body it sends: 23306
bytes with the earlier policy, 13648 now. Of those, 11429 are the code-mode tool
definitions that the model's catalog entry requires; no tested setting removed
them. The account's own tools are not visible in this check. Repeat it after a
Codex update, without an account or usage:

```powershell
$env:AGENT_AT_WIRE_CODEX = "<path to codex.exe>"; $env:AGENT_AT_WIRE_MODEL = "gpt-6.3-astra"
go test -count=1 -v -run WakeCodexWire .
```

Claude's safe mode reported no installed plugins, hooks or skill folders and no
claude.ai connectors. Its own built-in plugins still load.

## Signed-out Windows execution: --logon password (v0.4.0)

Registering a job with `--logon interactive`, the default, keeps the released
`InteractiveToken` contract unchanged. `--logon password` registers the same
task with `LogonType=Password`, which Windows runs in a non-interactive batch
session, so the reservation survives a maintenance restart that leaves the PC at
the sign-in screen. Every other term is deliberately identical: least privilege,
one time trigger, `StartWhenAvailable=false`, no wake-to-run, no repetition and
no retry. There is still no catch-up, so a reservation whose time falls inside a
shutdown window does not run in any mode.

Registration prompts for the password on the console with echo disabled and
accepts no other source, so the credential cannot arrive from a flag, a file, an
environment variable or redirected input. It reaches Task Scheduler on the
existing structured stdin pipe to the PowerShell helper, never through a command
line. `persistentJob` does not gain a password field; `jobVersion` stays at 1 and
the new optional `Logon` value is absent in records written before this change,
which continue to load, list, remove and execute as interactive jobs.

### Environment evidence collected before implementing

On the target account (standard user, not a member of Administrators, password
sign-in, no Microsoft Account), registering an `S4U` task was refused with access
denied, while an `InteractiveToken` task registered and ran with result `0x0`.
The maintainer then registered a `Password` logon task through the Task Scheduler
UI and ran it on demand: registration succeeded and the last result was `0x0`.
A password-logon task runs in a non-interactive session even while its owner is
signed in, so that on-demand run demonstrates the logon path without signing out.

### Automated checks

Shared `taskXML`/`validateTaskXML` tests assert that switching to password logon
changes the logon type and nothing else, that a read-back reporting `Password` or
`InteractiveTokenOrPassword` satisfies a password job while `InteractiveToken`
does not, that a password read-back never satisfies an interactive job, and that
ownership accepts the registered SID or the resolved account name and no other
value. Store tests assert that the typed password reaches `Create`, is absent
from `request.json`, and is absent from the spec rebuilt from the record for
read-back and removal, and that a failed prompt leaves no job directory and no
task. Windows backend tests assert the credential and `TASK_LOGON_PASSWORD` are
sent only for a password job, that a password job without a password is refused,
and that an interactive job carrying a password is refused.

### Native acceptance

The CI job `signed-out Windows` creates a local standard account that has never
signed in and runs `TestPersistentPasswordLogonNative` as that account from a
batch task, so none of its jobs can find an interactive session.

| Claim | Observation |
| --- | --- |
| Runs while signed out | The password job produced one result, exit 23 from the fixture, and its logs |
| The account really had no session | An interactive job due at the same time never started |
| Read-back | Windows reported the owner as the SID and `LogonType` as `Password` |
| Wrong password | Refused by the logon check, with no job folder left |
| Missing "Log on as a batch job" right | Refused by the logon check (`TestBatchLogonRightNative`) |
| Password changed after registration | The job never started and stayed reserved |
| Credential storage | The password is absent from the request, result and both logs |
| Removal | OS task and private data gone for all three jobs |

`TestLogonPasswordPromptDoesNotEcho` types into a real hidden console and reads
the screen back: the prompt is shown, the password is not, and the console mode
is restored. It fails when echo is left enabled.

Not covered: an actual PC restart to the sign-in screen, and a Microsoft or
domain account.

## Native schedulers in CI

The `native scheduler` jobs register a real one-time job, let the registering
process exit, and check one execution, its logs and result, refusal of a second
start, and public removal. They pass on Windows Task Scheduler, a Linux systemd
user manager and a macOS 15 Intel launchd GUI domain, each from a folder whose
name holds Japanese, a space, `$` and `%`. This supersedes the statements below
that native Linux and macOS execution is unverified.

They found three defects present in v0.3.0, now fixed with regression tests:

- Linux: a space in the folder holding agent-at produced a job that registered
  and never ran.
- Windows, elevated administrator: every registration was refused, because new
  folders were owned by Administrators.
- Windows: registration reported failure when Task Scheduler returned the start
  time in another notation or offset, for example on a PC set to UTC.

Not covered: PC restart, lock screen, suspend, Apple Silicon, macOS Keychain
access and real model requests on Linux or macOS schedulers.

## Persistent jobs / Issue #3

Execution contract and result authority:
[Issue #3](https://github.com/yasuyuki/agent-at/issues/3).
The candidate is based on wake PR #2 (`024a7da11fd6521e6950e3e15ec1372c64dc9008`),
with a separate dependent PR targeting `feat/wake-1`. No merge, release, tag,
distributed executable or permanent operational task is part of this change.

### Implementation and evidence map

| Contract | Implementation and reproducible evidence |
| --- | --- |
| Original Windows CLI, headless constraints, list/remove independence | `main.go`, `TestPersistFlagContract`; existing scheduling/resume/wake tests remain in `go test ./...` |
| Fixed time, prompt-file snapshot, private JSON and environment allowlist | `persist.go`, `TestPersistRegistrationSnapshot`, `TestPersistEnvironmentSnapshot`, `TestPersistRejectSavedSchemaAndOwner` |
| Save before OS registration, failure/uncertainty handling | `TestPersistRegistrationFailures`, `TestPersistRegistrationSerializesRemoval`; no CLI is started by registration tests |
| One OS time trigger, InteractiveToken/LeastPrivilege, no missed-run catch-up | Shared `taskXML`/`validateTaskXML` and `TestTaskXML*`/`TestValidateTaskXML*`; Windows backend uses standard system-directory PowerShell COM only for management, with structured JSON stdin/HRESULT results and TASK_CREATE |
| Once-only start, crash/result-unknown preservation, cancel/start exclusion | `TestPersistExecuteOnceAndResults`, `TestPersistCancelStartRace`, `TestPersistFailedDeleteCancelsLocally`; exclusive durable start marker plus OS-released file lock held through child exit/deletion |
| Headless argv/stdin, cwd, result/log retention and exit code | `TestPersistHeadlessRealHelper` runs both fake vendor CLIs and resume through the shared `prepare` implementation |
| Wake one-run/auth/environment/Job handling | Shared `prepareWake`, `checkWakeAuth`, `wakeEnvironment`, `runWakeResult`; `TestPersistWakeRebuildsAndAuthenticatesAtExecution` plus existing `TestWake*` tests. No second wake runner |
| Private storage | Windows known-folder lookup, current SID, protected current-user DACL and reparse rejection in `persist_platform_windows.go`; native-only platform tests cover lock exclusion/deletion and DACL rejection |

Registration holds the same lifecycle lock as execution/removal. If registration
crosses its scheduled time, its retained job is reported as unconfirmed rather
than successful. `started.json` is created exclusively and flushed before child
launch. A missing result after wrapper/PC termination does not prove the model
request was absent and never causes replay. An incomplete result is reported
unknown. This does not offer exactly-once acceptance by an external service.

Read-back verifies the saved principal, trigger, action and required settings.
A definite TASK_CREATE error removes only the newly created payload. Transport
or read-back uncertainty retains the ID/task/data and reports the recovery path;
there is no automatic re-registration. A failed removal retains cancellation
state, preventing later start. Prompt or credential bytes are not in Task XML.

### Linux and cross-target checks

From the source checkout, with the existing Go toolchain:

```sh
go test ./...
go vet ./...
go test -race ./...
```

Windows amd64 `go vet ./...`, test cross-compilation and application build,
plus Linux amd64/macOS arm64 application builds, are run for the candidate.
The exact commands, exit statuses and revision are recorded in Issue #3's
result comment. Cross-compilation does not exercise Task Scheduler, DACLs,
PowerShell COM, Windows Job nesting or a desktop session.

### Windows native acceptance still required

The [first Windows return](https://github.com/yasuyuki/agent-at/issues/3#issuecomment-5683729635)
tested `f9eaff1` on Windows 11 x64 25H2, Go 1.27.1 and Node 26.5.0 in a
non-elevated Medium-integrity owner session. Native vet/build passed, but
the suite failed `TestWakeCmdEmptyArgsAndLiteral` and both actual Scheduler
subtests failed XML read-back. The receiver cleaned both trial tasks/data.
Native race could not run with the existing `CGO_ENABLED=0` setup; no toolchain
installation is required merely to repeat that unavailable check.

The repair accepts the UTF-16 declaration on an already-decoded COM XML string
without decoding its JSON-transported UTF-8 bytes again. Unknown encodings and
changed task policies still fail validation. See `TestTaskXMLCOMStringEncodingDeclaration`.
Empty `.cmd` arguments now use literal `""` instead of an undefined environment
reference; the existing native argv round-trip test remains the acceptance.
The Scheduler test registers cleanup before registration, identifies its own
records by the unique fixture paths even if no success message is produced,
and retains fixture files on failure for recovery. It does not delete unrelated
jobs or bypass public removal checks. The repair still needs native re-acceptance.

Sources for the string boundary: [RegisteredTask.XML is a string](https://learn.microsoft.com/en-us/windows/win32/taskschd/registeredtask-xml)
and [Go XML decoder charset handling](https://pkg.go.dev/encoding/xml#Decoder).

The [second Windows return](https://github.com/yasuyuki/agent-at/issues/3#issuecomment-5683970457)
confirmed `c1cb032` passes the native empty-argument test, full normal suite and
vet. Scheduler read-back/remove still failed because its export omits default
values. Both trial jobs were cleaned by the receiver. Saved and OS exit values
were 23 in both jobs, a limited observation rather than complete E2E acceptance.

The next repair resolves omitted values using the
[Microsoft settings/trigger schema](https://github.com/MicrosoftDocs/win32/blob/docs/desktop-src/TaskSchd/task-scheduler-schema.md)
and [default low privilege context](https://learn.microsoft.com/en-us/windows/win32/taskschd/security-contexts-for-running-tasks).
RunLevel defaults to LeastPrivilege, both Enabled values to true, and the four
availability/wake/idle/network conditions to false. IgnoreNew may also be
omitted. Battery restrictions default to true and the execution limit to PT72H,
so their omission still fails the requested false/PT0S contract. Explicit
empty, duplicate, malformed or conflicting values are not defaulted. Owner,
logon type, action and time remain mandatory and exact.
`TestTaskXMLOmittedDefaults` reconstructs the reported omissions synthetically;
`TestOmittedXMLRegistrationListAndRemoval` tests the shared lifecycle against
that representation. These are not captured native XML or a new native pass.
Repeat the existing native order on the new candidate before later acceptance.

Use a **native Windows standard-user session** with Go and the candidate source
revision from Issue #3, preserving unrelated checkout changes. The existing
Go commands in the README apply. From that checkout in PowerShell:

```powershell
go test ./...
go vet ./...
$env:AGENT_AT_PERSIST_NATIVE = '1'
go test -run '^TestPersistentTaskSchedulerNative$' -v .
Remove-Item Env:AGENT_AT_PERSIST_NATIVE
```

`TestPersistentTaskSchedulerNative` is opt-in because it registers short-lived
OS tasks. It builds the real application and the network-free
`testdata/persist-agent` fixture, registers through the public CLI, observes that
registration exits before the fake agent starts, checks saved logs/exit 23,
checks duplicate execution, then removes its own jobs. A Node-backed `.cmd`
case runs when Node is on PATH; a skip leaves that acceptance incomplete.
All fixture paths are temporary, no real authentication or model request is
used, and failures report the affected job for cleanup through `--remove`.
The test itself remains alive as an observer: it proves registration-process
exit, **not closure of every terminal**. Native test code is cross-compiled
here but has not been executed here.

The receiving Windows agent must record the following separately in Issue #3:

1. Build the application and the existing fake fixture into a retained disposable
   test directory. Register a short future normal fake request, note its ID and
   private directory, then close the registering terminal. With no original
   terminal remaining, verify after the time that exactly one marker, the
   result and logs exist. Observe the waiting interval for absent agent-at,
   fake CLI and MCP processes. Remove that specific job afterward.
2. Exercise `.exe` and `.cmd`/Node scheduling under the same signed-in standard
   user, preserved PATH/authentication roots, Unicode/spaced/shell-character
   paths, and confirm the Task Scheduler's last result agrees with the child
   exit code. Native tests cover part of this; record skipped cases explicitly.
3. Execute a fake wake from an actual scheduler parent Job, with synthetic
   file-auth fixtures only, and verify timeout and descendant cleanup using
   the existing Windows Job tests as the expected behavior. Ordinary direct
   Job tests alone do not prove nested Task Scheduler execution.
4. On an available disposable Windows VM, test reservation before reboot then
   sign-in before the time, and execution while screen-locked. Test a missed
   time while unavailable without next-day/catch-up requests. Do not reboot,
   sign out or lock the user's working PC without explicit authorization.
   With no suitable VM, retain these as unverified.
5. With already available subscription file authentication, run only the
   minimum scheduled real wake necessary to verify the new environment and
   scheduler path. Do not repeat Issue #1's full measurements, create API
   credentials, change authentication or install permanent tasks. Record
   unsupported/expired authentication as a failure, without fallback.

The Linux source environment has no Windows desktop execution capability or
authorized outward connection path. The registered Windows controller is the
proposed receiver; availability in the catalog is not proof of reachability,
receipt or successful execution. Keep the PR Draft and Issue open until the
required native acceptance is returned. Sanitized result summaries, revisions,
OS/CLI versions and test pass/fail belong in Issue #3; private raw prompts,
authentication data and CLI logs do not. Issue #1 only receives a relationship
reference; its existing acceptance remains separate.

## Wake / Issue #1 (2026-09-15, unreleased)

Execution contract and result authority: [Issue #1](https://github.com/yasuyuki/agent-at/issues/1),
revised 2026-09-15. Base main: `6a4f44c185952d3a48045658de68d18c5e36f5ea`.
Normal scheduling/resume is unchanged. Wake prepares one argv/stdin/temp cwd
before waiting; its cancellation context remains active after firing. Unix
process groups and Windows suspended-start Job assignment own child cleanup.
No service retries, auth relocation, configuration replacement, tags or releases.

### Adopted CLI policy and evidence

- Codex 0.154.0: `exec --ignore-user-config --ephemeral --skip-git-repo-check
  --sandbox read-only`, approval `never`, short cwd-relative instructions,
  low effort, skills catalog/bundled skills disabled, skill dependency install
  and shadow search disabled, hooks/memory/shell/snapshots/multi-agent/goals,
  plugins/Apps/remote plugins and web search disabled; history persistence none.
  Settings were checked against the
  [0.154.0 schema](https://github.com/openai/codex/blob/rust-v0.154.0/codex-rs/core/config.schema.json)
  and the corresponding [config loader](https://github.com/openai/codex/blob/rust-v0.154.0/codex-rs/config/src/loader/mod.rs),
  [skills configuration](https://github.com/openai/codex/blob/rust-v0.154.0/codex-rs/config/src/skills_config.rs),
  [extension setup](https://github.com/openai/codex/blob/rust-v0.154.0/codex-rs/app-server/src/extensions.rs)
  and [plugin loader](https://github.com/openai/codex/blob/rust-v0.154.0/codex-rs/core-plugins/src/manager.rs).
  Unknown-key acceptance was not used as proof. The `skip_host_skill_discovery`
  feature does not suppress discovery with this CLI's registered host provider,
  so it is not included. `forced_login_method` can log out mismatched credentials
  and is deliberately not used. File authentication is checked read-only.
- Claude Code 2.1.268: `--print --safe-mode --setting-sources "" --tools ""
  --max-turns 1 --no-session-persistence --output-format text --system-prompt …
  --effort low --`; no positional `-`. The installed help/source and
  [official CLI](https://code.claude.com/docs/en/cli-reference),
  [safe mode](https://code.claude.com/docs/en/debug-your-config),
  [authentication](https://code.claude.com/docs/en/authentication) and
  [environment variable](https://code.claude.com/docs/en/env-vars) references
  establish the selected policy. Child-only
  `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` suppresses session-title inference
  and the optional MCP registry fetch. `--disable-slash-commands` would not stop
  startup's bundled-skill enumeration and is not redundantly added.

Real Linux requests used existing ChatGPT and Claude Pro OAuth file credentials,
original authentication homes, and clean CLI default models. `TestWakeLive`
was explicitly enabled for each vendor executable. It uses the actual
parse/prepare/schedule/run functions with test-only structured output/debug
flags. Normal startup has no diagnostic flag, capability probe or logging DB.
Private raw traces remain outside Git; selected nonsecret observations follow.

| Observation | Codex | Claude final |
| --- | --- | --- |
| CLI | 0.154.0 | 2.1.268 |
| Actual model | gpt-6-astra | claude-sonnet-5 |
| Literal response / process exit | `ok` / 0 | `ok` / 0 |
| Launch to natural exit | 5.598 s | 2.125 s |
| Input / output / reasoning tokens | 4522 / 5 / 0 | 503 / 4 / 0 |
| Cached input | 3328 | 0 |
| Service timing | not separately observed | 1510 ms API time reported by CLI |
| Additional inference | no additional inference event observed | modelUsage contains only claude-sonnet-5 |
| Temporary cwd removed | yes | yes |

Codex structured events were `thread.started`, `turn.started`, one
`item.completed` agent message `ok`, then `turn.completed` with the usage above.
Debug reported `auth_mode: Some(Chatgpt)`, `auth_credentials_store_mode: File`,
low effort, approval Never, `thread_start.dynamic_tool_count=0` and zero loaded
execpolicy files. It shut down its thread normally. The captured logger scope
does not establish an exhaustive inventory of subprocesses, network requests
or filesystem reads, nor expose the complete model input. In particular, no
exact skill/project context byte count is claimed from these logs. Catalog
exclusion and bundled-skill disabling are grounded in the adopted version's
configuration/source; user/system skill-root metadata discovery can remain.

Claude final debug reported safe-mode connector suppression, zero enabled
plugins, skill-directory discovery skipped, zero registered hooks and no
marketplaces declared. It still builds an internal list of 40 bundled skills,
sets up filesystem watchers and performs internal initialization. The final
trace has no MCP registry fetch or `generate_session_title` request. Full
wire-input/context and an OS-wide process/network trace were not captured;
absence from logs is not a claim of zero filesystem operations or all network
traffic. Managed hooks/policy and authentication are not bypassed.

An initial Claude smoke exposed a real requirement failure: automatic title
inference used Haiku (900 input / 9 output tokens) in addition to the literal
reply (503 / 4). Its total launch-to-exit was 5.388 s. This prompted the official
nonessential-traffic setting and exactly one corrective smoke. The final
modelUsage contains only the requested-model response. This was defect
verification, not a quota/reset experiment or a repeated benchmark; no speedup
percentage or comparison with normal startup is claimed. Each timer invocation
started its CLI once; CLI-internal HTTP count is not guaranteed.

### Automated checks and remaining scope

Go 1.27.1 Linux amd64, the existing project's required toolchain version, was
used from an official archive verified against its published SHA-256. Tests
cover wake flag presence/exclusions, literal preservation, fake-agent argv/stdin,
private cwd and cleanup, one scheduled launch after wall-clock changes, retained
exit codes, timeout and cancellation, authentication rejection without mutation,
and process-group descendants. Windows tests additionally cover empty `.cmd`
arguments, shell characters, length/quote rejection and suspended Job descendant
cleanup for `.exe`/`.cmd`. Independent review found and fixed shared test-buffer
races, Windows authentication-profile location and relative-auth-root ambiguity.

Final command results are recorded with the result commit in Issue #1:
`go test ./...`, `go vet ./...`, `go test -race ./...`, Windows amd64 vet/test
cross-compilation/build and macOS arm64 cross-build. The Windows executable and
`dist/SHA256SUMS` are updated together. Cross-compilation is not native execution.

Unverified: Windows 10/11 native execution (including installed vendor `.cmd`,
Job behaviour, Ctrl+C console delivery), macOS native execution, organization
mandatory-policy variants, keychain-only credentials, and complete wire-context
or OS-level discovery/communication inventories. Claude wake on macOS is refused
because its keychain auth route cannot be safely classified here. Unknown/API,
gateway/federation and host-managed credentials fail before a model request;
there is no API-provider fallback. The result does not prove usage-window start,
reset, zero consumption, or rollout to another environment. The Issue remains
the result and remaining-acceptance ledger.

Earlier sections below describe their original revisions, not wake acceptance.

Status as of 2026-09-10: the **v0.2.0** command/build is **agent-at**, with Codex
and Claude Code selected by `--agent`. The repository is now [yasuyuki/agent-at](https://github.com/yasuyuki/agent-at).
The **codex-at v0.1.0-preview.1** ZIP is retained as a separate historical release. Historical Windows results below apply to that earlier build,
not to native acceptance of the new Claude adapter or the UTF-8 display fix.

## Agent selection and Claude Code (2026-09-10)

Contract: rename the command/executable to `agent-at` / `dist/agent-at.exe`;
select `codex` (default) or `claude` with `--agent`. Both must support scheduled
new tasks, exact `resume` messages to a selected saved session, stdin in
headless mode, UTF-8 prompt files, model/additional directories, process exit
codes and existing terminal/console behavior. `--agent-path` and
`--no-auto-approve` replace the Codex-specific timer option names. Release
history is retained. The repository was subsequently renamed from `codex-at`
to `agent-at`; the initial release artifact names are unchanged.

Implementation: Codex uses its existing CLI arguments; Claude uses `--print`
for headless stdin, `--resume=ID` for the saved conversation, process cwd for
`--cd`, and `--permission-mode auto` by default. Opt-out leaves the selected
agent's approval configuration unchanged. No permission-bypass flag is added.
Claude's own interactive renderer is retained. CLI semantics were checked
against installed Claude Code 2.1.267 and its
[official reference](https://code.claude.com/docs/en/cli-reference).

Executed on Linux using the existing Go 1.27.1 toolchain:

- `go test -race ./...` and `go vet ./...`: passed. Both agents' fake processes
  receive Japanese, multiline/long prompts, cwd, model/additional-directory
  arguments, approval choice and resume input. Agent selection resolves the
  corresponding executable; unsupported agents are rejected before waiting.
- Windows amd64 vet, test cross-compilation and `dist/agent-at.exe` cross-build:
  passed. `.cmd` round-trip and resume tests cover both agents but have **not
  executed on native Windows** for this update.
- macOS arm64 cross-build: passed; not a native execution test.
- Real Claude Code 2.1.267: a disposable saved conversation received a marker
  without tools; `agent-at --agent claude --headless --resume ID` sent only
  `resume` and returned that remembered marker, exit 0. A separate scheduled
  new request through the timer also returned its exact marker, exit 0.
  Both selected the default automatic-review option; no tool approval was
  exercised, so this does not prove an actual auto-mode approval decision.

Remaining: Claude interactive rendering, actual Claude tool approvals and
Windows native/desktop execution with `.exe` and installed `.cmd`. The prior
Windows 10 job success is user-confirmed for Codex, with Japanese mojibake
reported. The new console fix and continuation after real quota recovery
remain unverified on that desktop. Existing checks below retain their stated
historical scope. Current binaries, temporary directories and build commands
use `agent-at`; historical commands naming `codex-at` refer to their recorded
older build. Use the current README for executable names and options.

## Resume and terminal update (2026-09-10)

Contract: `--resume ID` must reopen that saved Codex conversation and send only
`resume`; `--at` optionally delays it. New requests retain their required time.
Default interactive execution must keep the caller's console and environment;
`--new-console` explicitly requests the old Windows dedicated window. Configure
UTF-8 console input/output during Codex execution and restore prior code pages
on return. Codex's configured tool shell is unchanged.

Verified on Linux with Go 1.27.1 (official archive checksum rechecked):

- `go test -race ./...` and `go vet ./...`: pass. Immediate/scheduled resume,
  prompt conflicts, exact interactive argument/headless stdin payload, session
  ID forwarding and default attached-process exit status are covered.
- Windows amd64 `go vet ./...`, `go test -c` and application cross-build: pass.
  The new native tests check console UTF-8/restoration, dedicated-child code
  pages and exact `.cmd` resume arguments; they have **not run on Windows**.
- Real Codex 0.154.0 headless resume: a disposable conversation was given a
  marker to remember without tools. The rebuilt timer sent only `resume` and
  received the remembered marker; the resumed session ID matched the original,
  exit 0. This proves conversation continuity, not usage-limit reset handling.

Remaining acceptance: execute the native tests and observe Japanese input/output
on Windows 10/11 in the inherited terminal and `--new-console`, using both native
Codex and its installed `.cmd` shim. Confirm a previously limit-stopped session
continues after quota recovers. Font rendering, visible interactive resume and
actual limit recovery are not established by cross-compilation or the Linux test.
The new executable/checksum are in `dist`; the initial GitHub Release ZIP has
not been replaced by this update.

## Contract and implementation

The standalone Windows x64 timer must validate and snapshot a one-time local
reservation before waiting, launch once after its deadline (including resume),
and preserve the Codex invocation, approval choice, working directory and
process/console lifetime. Linux/macOS use the caller's terminal and must not be
rejected solely because of their OS. Windows `.cmd` is supported without
embedding the request in shell code; long interactive requests use a temporary
UTF-8 file. No scheduler service, persistence, retries, private launcher or
external timer runtime is part of the product.

The deliverables are source, tests, the unsigned `dist/codex-at.exe`, checksum,
English CLI, English/Japanese README and MIT license. The integration branch is
`main`. A preview does not assert full acceptance of every target OS or scenario.

## Executed

Host: isolated Linux x86-64; source: this repository. Toolchain: Go 1.27.1,
returned as stable by <https://go.dev/dl/?mode=json> on 2026-09-08. The Linux
amd64 toolchain archive matched the official SHA-256:
`63d339f0da5ab53635a56f2490a7984dfe12dfcff22ad749f63edaf590168445`.

| Check | Result / scope |
| --- | --- |
| `go test -race ./...` | Passed on Linux; civil-time validation, next-day/year rollover, New York and Lord Howe DST folds/gaps, Apia skipped date, controllable clock resume/backwards jump/cancel/exactly-once |
| Process tests | Passed on Linux; fake Codex receives Japanese, newlines, quotes, shell metacharacters, long prompts, working directory, approval/model flags and stdin unchanged; stderr and exit 23 preserved; temporary prompt cleanup on exit/start failure |
| Input tests | Passed on Linux; UTF-8 BOM, invalid/empty text, unreadable/missing file, mutually exclusive prompt inputs, directory errors |
| `go vet ./...` | Passed for Linux and Windows targets |
| Windows x64 test build | Passed (`go test -c`); **not executed** |
| Windows x64 application build | Passed with `CGO_ENABLED=0`, `-trimpath`, `-buildvcs=false`; PE32+ x86-64 console executable targeting Windows 10.00 |
| macOS arm64 application build | Passed with `CGO_ENABLED=0`; **not executed** |
| Linux CLI subprocess checks | Two independent timers each launched one fake Codex at the same deadline, preserving BOM-file content/stdin/cwd/default approval flag; real SIGINT while waiting returned 130 with no Codex launch |
| Real Codex headless on Linux | Passed: timer invoked Codex 0.153.4, inherited model `gpt-6-astra`, returned exact `CODEX_AT_SMOKE_OK` and exit 0 |
| Independent source review | Windows cmd quoting, IPC and cleanup reviewed; non-character key handling fixed to use `ReadConsoleInputW`; Windows runtime behavior remains unverified |

The real-Codex smoke requested only the fixed response and prohibited tools and
file changes. `--approve-for-me` was supplied and accepted; stderr reported
`approval: on-request` and `sandbox: workspace-write`. No approval request was
triggered. This proves initial prompt/stdin and option acceptance for this Linux
invocation only. It does **not** prove automatic review of shell, filesystem,
network, MCP or other tool requests, or any Windows behavior. Do not infer that
`on-request` means automatic review was exercised or that the flag was ignored.

## Windows native results (2026-09-08)

Restored the complete `codex-at-handoff.bundle` into a new independent checkout,
on `main` at `e6d9707c2f9ac22b2c030d54059126ec810d80a4`, with a clean initial
working tree. No existing directory was overwritten. Origin is the local bundle,
not a published remote.

Host: native Windows x64, build **26200.9168**, display version **25H2**
(Windows 11; the legacy registry ProductName still says Windows 10 Pro).
Go **1.27.1 windows/amd64**, official Windows ZIP SHA-256
`a3911b5e0e1b1053f25ed0675f4c1c6aad1e2bfcf253df2b9be4caabd2edd95d`,
verified against <https://go.dev/dl/?mode=json> before extraction.
The installed native Codex executable reports **0.153.4**, matching the latest
CLI entry in the [official changelog](https://learn.chatgpt.com/docs/changelog)
checked on this date. Existing authentication/configuration were used unchanged.
No installed `.cmd` shim was found; the actual cmd.exe parser was exercised with
the existing synthetic `%*` forwarding test shim.

| Check | Result / scope |
| --- | --- |
| Native `go test ./...`, `go vet ./...`, Windows x64 build | Passed before the fix; original native build hash matched the bundled executable |
| Native process tests | `.exe` and real `cmd.exe` with synthetic `.cmd`: Japanese, long/multiline requests, shell metacharacters, trailing slash, model/approval flags, stdin/stderr, exit 23, temporary-file read/cleanup and missing-executable cleanup passed |
| Native dedicated console test | Production IPC launched a fake Codex in a new console, read the long prompt, acknowledged launch and removed its directory; visual output, key handling and actual window closure were not observed |
| Native scheduler tests | Simulated clock resume/backwards change, cancellation and exactly-once passed; physical suspend and console Ctrl+C remain untested |
| Real headless initial response | `--at` set to local now + 3 seconds, `--headless --codex <installed native exe>`; request `Reply with exactly CODEX_AT_WINDOWS_OK. Do not use tools or change files.`; inherited `gpt-6-astra`, exact response and timer exit 0 |
| Real explicit model / close flag | `--headless --close-on-exit --model gpt-6-astra --cd <disposable Git repository>`; explicit model applied, output and exit 0 returned |
| Real automatic review | In the preceding invocation, explicitly requested one `exec_command` with `sandbox_permissions=require_escalated`, command `Write-Output CODEX_AT_APPROVAL_OK`; a separate `guardian_review` record returned `risk_level=low`, `user_authorization=high`, `outcome=allow`; the command then output the marker and exited 0, with no human approval interaction |
| Real long headless / opt-out | Rebuilt exe, `--headless --no-approve-for-me --prompt-file <UTF-8 BOM file>`; 2,000 repetitions of Japanese and shell metacharacters plus a tool-free marker request; `CODEX_AT_LONG_OK`, exit 0, inherited model; Codex reported `approval: never`, existing workspace-write sandbox |

The automatic-review row proves headless automatic review for this explicit, harmless shell
escalation on this Windows account/version/model. It does not establish denial
handling, interactive automatic review, network, MCP, sensitive file operations,
or every possible approval boundary. Unlike the earlier Linux smoke, an actual
review request and decision were observed, not merely option acceptance.

Independent review found that Unix mode bits did not protect temporary request
files on Windows. The actual TEMP ACL allowed additional principals to modify
children. The fix creates the directory atomically with a protected current-user
DACL and an inheritable file/directory ACE, before writing any request bytes.
The regression inspects both directory and file ACLs, checks inheritance is
blocked on the directory, and requires exactly the current-user FullControl ACE.
It does not impersonate another account. Normal Codex sandbox access to this
directory must still be verified in the interactive long-request check below.

After the fix, native `go test ./...` (including the ACL regression) and
`go vet ./...` passed. Windows x64 was rebuilt with `CGO_ENABLED=0`, `-trimpath`
and `-buildvcs=false`; `dist/SHA256SUMS` was regenerated from that executable.
Linux amd64 and macOS arm64 cross-builds also passed; they are not native tests.

### User-observed interactive smoke (2026-09-08)

The user reported that all five requested handoff steps worked with the rebuilt
executable: launch from PowerShell at local now + 10 seconds with
`Reply exactly CODEX_AT_SMOKE_OK.`, observe that response in the dedicated
console, send `Reply exactly SECOND_OK.` and continue the same conversation,
enter `/quit` and observe retained history and the key-wait message, then press
an arrow key and observe the window close. These are user-observed results,
not desktop observations by the agent. No repeat of these steps is required.
The report covers those five steps; it does not establish physical resume,
Ctrl+C, `--close-on-exit`, F-keys, long interactive file reading, interactive
automatic review, installed `.cmd` integration or another OS.

## Remaining Windows acceptance

Use both a Windows 10 x64 and Windows 11 x64 desktop session with a usable
console and installed/authenticated Codex. Open PowerShell in this repository's
Windows checkout. Follow the build/test commands in the README. `go test ./...`
executes actual `cmd.exe` and opens a short-lived dedicated console; no AI
service is used by those tests. The Windows tests cover `.exe`/`.cmd`, special
characters and trailing directory separators, model/approval arguments,
headless stdin/stderr/exit code, child launch acknowledgement and temporary file
cleanup. Run this on both OSes; a cross-build or Wine run is not a replacement.

For live Codex, use the native executable path with `--codex`, then repeat with
the installed `.cmd` shim. Get paths from that installation; do not copy Linux
paths or invent a wrapper. The working directory must meet Codex's existing
requirements (for example a Git repository for `exec`). Keep settings and
approval policies unchanged except for the product's documented switches.
Record OS build, resolved Codex version/path type, exact timer inputs, result,
exit code and any limitation without recording credentials or private prompts.

A short interactive smoke, in PowerShell at the repository root:

```powershell
$at = (Get-Date).AddSeconds(10).ToString('yyyy-MM-ddTHH:mm:ss')
$timerArgs = @(
  '--at', $at
  '--cd', (Get-Location).Path
  '--', 'Reply with exactly CODEX_AT_SMOKE_OK. Do not use tools.'
)
.\dist\codex-at.exe @timerArgs
```

Use this matrix for the remaining checks with harmless synthetic requests.
The ordinary native interactive smoke, second message, normal exit/history and
arrow-key close are already user-confirmed above; the launch-acknowledgement
timing and F-key variants retain their narrower automated/unverified scope.

| Operation | Required observation |
| --- | --- |
| Default interactive request | Caller's terminal is retained; timer waits for Codex and returns its exit code |
| `--new-console` interactive request | Parent exits after process-start acknowledgement; dedicated child displays the response |
| Continue with a second message | Conversation continues in the same Codex session |
| End Codex normally with `--new-console` | Prior output remains; the window stays open |
| Press an arrow/F-key in the held window | Window closes, not just for character keys |
| Repeat `--new-console` with `--close-on-exit` | Window closes only after Codex exits |
| Ctrl+C during a running interactive task | Codex handles the event; supervisor survives to clean up and hold the window after Codex exits |
| `--headless` with and without `--close-on-exit` | No dedicated window; original prompt on stdin, stdout/stderr and exit status reach caller |
| Native executable and `.cmd` with a long UTF-8 request file | File contents are intact; Codex actually reads and executes the file request; no prompt metacharacters become shell code |
| Codex normal exit/start failure | Its temporary `codex-at-*` prompt directory is deleted; failed launch is visible |
| Wait, cancel with Ctrl+C before deadline | Exit 130; no Codex process |
| Suspend until after the deadline and resume | Exactly one launch, without waiting the original remaining duration again |
| Two timers at the same time | Each runs independently once |
| Omit model / specify a supported model | Existing model inherited / explicit model applied |
| Default / `--no-approve-for-me` | Default flag accepted / flag absent; no fallback to weaker policies |
| Real approval-requiring operation in a disposable workspace | Record whether automatic review is requested, allowed/denied, and whether interaction is required, separately for interactive and headless |

The last row requires an operation that actually reaches Codex's approval
boundary for that environment. A tool-free answer or an operation already
allowed by the sandbox is insufficient. Use harmless disposable inputs and
record only the observed scope; do not generalize one approval to all tools.

The Windows verification session could run native Windows processes but had no
native desktop control surface. Visible history, continued interaction and arrow-key exit are confirmed
by the user above. Physical sleep/resume, Ctrl+C console delivery and real
interactive long-file reading remain unverified. Windows 10 task execution is
user-confirmed above; native automated tests on that OS and macOS execution remain unverified. The matrix above
remains the manual acceptance procedure; automated rows have the narrower scopes
recorded in Windows native results. Real installed `.cmd` integration remains
unverified. Opt-out was exercised with a tool-free request, not an approval test.
After future testing or fixes, update this record with the exact observed scope.
Do not treat checks outside the confirmed scenarios as completed.

## Initial preview artifact verification

The publication-preparation checkout integrates the Windows-tested source and
executable without changing application code. Linux race tests and vet,
Windows vet/test cross-compilation, and macOS arm64 cross-build pass after
integration. A Go 1.27.1 Windows x64 cross-build using `CGO_ENABLED=0`,
`-trimpath` and `-buildvcs=false` is compared byte-for-byte to the native Windows
executable; the published checksum must refer to that same binary.

The Windows ZIP retains the README directory layout: `dist/codex-at.exe`,
`dist/SHA256SUMS`, both READMEs, `LICENSE`, and the verification, release
notes and Go license notice under `docs/`. It includes no Git bundle, private workspace records or
credentials. Extract it before running the README commands. Checksums establish
integrity, not an Authenticode signature. The executable remains unsigned.


## v0.2.0 release artifacts

The v0.2.0 source keeps the application code from the agent-selection update.
Release preparation runs Linux `go test -race ./...` and `go vet ./...`, Windows
amd64 vet/test cross-compilation, and Windows/macOS cross-builds using Go 1.27.1.
The Windows rebuild must match the tracked `dist/agent-at.exe` byte for byte;
`dist/SHA256SUMS` identifies that executable. This reproducibility check does
not establish native Windows execution of the new features.

`agent-at-windows-x64.zip` includes `dist/agent-at.exe`, `dist/SHA256SUMS`, both
READMEs, `LICENSE`, and the verification, release notes and Go license notice.
`agent-at-source.zip` is a Git archive of the release commit under `agent-at/`.
`SOURCE-COMMIT.txt` identifies the exact commit shared by the release tag and
both ZIPs. Top-level `SHA256SUMS` covers both ZIPs and `SOURCE-COMMIT.txt`.
The ZIP manifests and extracted executable hash are checked before publication;
public downloads are compared with the prepared artifacts after publication.
The executable is unsigned. All platform and approval limits above still apply
when publishing this version as a regular release.
