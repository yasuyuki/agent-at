# agent-at v0.5.0

A finished reservation now tells you which conversation it created.

## Changes

- `result.json` of a `--persist` job has a `session_id`. Use it to open the
  conversation, or continue it with `--resume`. It is recorded for Claude and
  Codex, for new and resumed conversations.
- The field is absent for `--wake`, which saves no conversation, when the CLI
  could not be started, and when Codex printed no ID. A failed run can carry an
  ID whose conversation the CLI never saved.

## Upgrading from v0.4.0

- Existing reservations keep working if you replace the executable at the same
  path, and their results get a `session_id` too.
- New Claude conversations now start with `--session-id`. A Claude Code version
  without that option fails; v0.5.0 was checked with 2.1.355.
- If you go back to an older agent-at, its `--list` reports results written by
  v0.5.0 as unreadable. The files are intact and `--remove` still works.
- From v0.3.0, also read the
  [v0.4.0 notes](https://github.com/yasuyuki/agent-at/releases/tag/v0.4.0).

## Downloads

| Asset | Contents |
| --- | --- |
| `agent-at-windows-x64.zip` | Windows x64, `dist/agent-at.exe` |
| `agent-at-linux-x64.tar.gz` | Linux x64, `dist/agent-at` |
| `agent-at-macos-x64.tar.gz` | macOS Intel, `dist/agent-at` |
| `agent-at-macos-arm64.tar.gz` | macOS Apple Silicon, `dist/agent-at` |
| `agent-at-source.zip` | Source at the tagged release commit |
| `SHA256SUMS` | SHA-256 checksums for archives and source-commit record |
| `SOURCE-COMMIT.txt` | Exact source commit |

Extract the archive before running. Keep the executable, installed agent CLI,
work directories and authentication paths stable while reservations exist.
The agent CLIs require their own installation and login. Windows binaries are
unsigned; macOS binaries are not Developer ID signed or notarized.

## Scheduling conditions and verification limits

The PC must be awake at the scheduled time. Windows does not catch up after
power-off or sleep. Linux needs a running systemd user manager and may deliver
late after suspend. macOS needs a GUI login domain and an unchanged time zone,
and may catch up at login or resume within the same year.

CI runs real one-time jobs with a local stand-in agent in Windows Task Scheduler,
a Linux systemd user manager and launchd on an Intel Mac, and runs signed-out
Windows jobs as an account that has never signed in. Not verified: a PC restart
before the scheduled time, a locked screen, suspend, Apple Silicon, macOS
Keychain access, and Microsoft or domain accounts with `--logon password`.
Session IDs were checked with the real CLIs on Windows only.

See the [English README](https://github.com/yasuyuki/agent-at/blob/v0.5.0/README.md),
[Japanese README](https://github.com/yasuyuki/agent-at/blob/v0.5.0/README.ja.md), and
[verification record](https://github.com/yasuyuki/agent-at/blob/v0.5.0/docs/VERIFICATION.md).
