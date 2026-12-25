# agent-at

agent-at runs an installed coding agent once at a chosen local time.

## Language

**Timer**:
A wait held by a running agent-at process in an open terminal. It ends with that process.
_Avoid_: Foreground job, schedule

**Job**:
One saved headless request together with its start record, result and logs, kept until it is removed.
_Avoid_: Task (the operating system's own entry), reservation for a job that has started

**Reservation**:
A **Job** that has not started. Removing it cancels the request.
_Avoid_: Pending task, queued job

**Registration**:
Saving a **Job** and confirming that the operating system holds its trigger. It says nothing about whether the request will succeed.
_Avoid_: Success, execution

**Wake request**:
The smallest request agent-at can send, made only to have the service receive one message at a chosen time.
_Avoid_: Ping, quota reset, waking the PC

**Logon mode**:
Whether a Windows **Job** needs its owner's desktop session at the scheduled time. `interactive` needs one and `password` does not.
_Avoid_: Elevated, service account

**Signed-out execution**:
Running a **Job** while its owner has no session on the PC. A locked screen is still signed in.
_Avoid_: Background execution, unattended execution

**Result unknown**:
The state of a **Job** that has a start record and no result. It may have consumed usage and is never resent.
_Avoid_: Failed, lost
