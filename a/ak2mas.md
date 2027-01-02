---
id: ak2mas
title: "hug team restart NAME: the same session goes on, in hug's own window"
state: todo
type: feature
priority: "high"
assignee: ["sheep"]
labels: ["team"]
rank: "zzzzzzzzzzz7"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "8.00"
---

## Goal
hug restarts a member or the foreman itself: the same conversation goes on, on the new version, in hug's tmux server.

## Purpose
Jørgen, 2 January 2027: 'So Hug manages you. And if you manage my hug, couldn't you resume your session?'

## Principle
The person restarts nobody by hand. No turn is cut off, no conversation lost, never two of one name.

## Details
Jørgen in chat, 2 January 2027: "why would I need to restart you? Are you not running in PIG alone? Or will you then be restarted inside Tmux? So Hug manages you. And if you manage my hug, couldn't you resume your session?"
Today (v2701.1.1): crab runs as hug team run foreman, pid 69717, in his plain window since 26 December; only a start puts a run in hug's tmux server. Config.Resume (team.go, pig --session FILE, ez1c9h) exists, but only reexec.go sets it, when hug's binary changed between two tasks; the foreman finishes no task, so it never gets there. No command resumes a member by name.
Wanted:
- hug team restart NAME: waits for the end of the turn, ends that pig, starts it again on its own session log (--session) with the installed hug, the role's model and thinking, in hug's own tmux server; also from a run in a plain window, which is left with one line: 'crab runs on in hug's own window: hug team run crab'. A member can ask it for itself (the foreman for itself): the work is done by a process that is not its child.
- hug team run NAME of a member that does not run: resumes its last session when there is one (after a reboot too); --new starts fresh.
- If the new start fails, the old session is named with the command that opens it. Never two at once (skc0rw's check), never a turn cut off, never a session log changed or removed.
Same code as reexec's resume. After skc0rw (same file, host.go). The page's restart in dr2dk4 uses this command.

## Depends on

- skc0rw
- kbtgaf
## Acceptance
- [ ] Test: hug team restart NAME from a plain window: the same session id goes on in hug's tmux server, with the installed hug, exactly one run of the name
- [ ] Test: a foreman restarts itself: its turn ends first, and its next turn comes in the same session
- [ ] Test: hug team run NAME of a member that does not run resumes its last session; --new starts fresh
- [ ] Test: a start that fails says which session it was and the command that opens it
- [ ] crab is restarted this way on this Mac and goes on in the same conversation

## Notes

crab, 2 January 2027: RULING, the order. Jørgen wants the better compaction in before crab itself is switched over ('because I think that is very important for focus before I switch you over'). That binds check 5 only: the code need not wait for jfhtt5, so the dependency is removed; check 5 is not done before jfhtt5 is released and crab says so. STEPS: (1) a plan note first: what a person sees at each step, where a message that arrives in between goes (none may be lost or doubled), what stands if each step fails, how the worker outlives the pig that asked (own process group, not its child), how one run per name holds while old and new overlap; (2) crab reads it; (3) red tests, then code. Base on origin/kbtgaf (host.go). Trials only with the stand-in pig, a scratch HUG_HOME and an own HUG_TEAM_HOST_LABEL: never on a live member. Limit 8 dollars.
