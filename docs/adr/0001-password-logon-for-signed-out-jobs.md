# Signed-out Windows jobs store the account password in Task Scheduler

A job had to survive a maintenance restart that stops at the sign-in screen. We register it with Task Scheduler's password logon, behind an explicit `--logon password`, and keep `interactive` as the default. Windows stores the credential; agent-at reads it only from the console and never saves it.

## Considered Options

- **S4U logon** needs no stored password, but registering it was refused for the standard user this targets, and it has no access to network credentials or encrypted files.
- **A service or SYSTEM task** needs administrator rights and would run the agent outside its owner's account and authentication.

## Consequences

- Changing the Windows password silently stops saved jobs, because the failure happens before agent-at starts.
- Registration performs a real batch logon first. Task Scheduler reports a missing batch logon right only as a success code.
