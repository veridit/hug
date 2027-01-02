---
id: ser5zk
title: "pig's bottom lines: one line with what Jørgen can use"
state: todo
type: feature
priority: "medium"
assignee: ["sheep"]
labels: ["pig", "tui"]
rank: "zzzzzzzzzzzs"
created: 2027-01-02
updated: 2027-01-02
parent: "gegp1a"
budget: "3.00"
---

## Goal
What is left of each subscription stands at the right of the folder's line, and the window gets a line back.

## Purpose
Jørgen, 2 January 2027: 'Can this be reduced to two lines ... saving one line?'

## Principle
Only what the person can use: folder, context until compaction, subscriptions, model and thinking.

## Details
Jørgen, 2 January 2027, with three pictures (attached): "Can this be reduced to two lines so that the status for the different subscriptions is shown to the right of the directory main and crab ... then to the right ... saving one line?"
Today pig draws three lines:
  ~/Projects/hug (main) • crab
  ↑1.7M ↓1.1M R220M W5.5M CH99.1% $99.408 (sub) 18.9%/1.0M (auto)            (anthropic) claude-opus-5-6 • high
  Claude ▲11/79% · GPT 0/1% · Kimi ▲0/52% · DeepSeek $93
Wanted, the subscriptions at the right edge as the model is on the line below:
  ~/Projects/hug (main) • crab                     Claude ▲11/79% · GPT 0/1% · Kimi ▲0/52% · DeepSeek $93
  ↑1.7M ↓1.1M R220M W5.5M CH99.1% $99.408 (sub) 18.9%/1.0M (auto)            (anthropic) claude-opus-5-6 • high
READ: pig puts every ctx.SetStatus (pig/hug/usage.go:102, 169) on a line of its own; that place cannot be changed. hug can draw the whole footer: ctx.SetFooterRenderer(func(width int) []string) (SDK surface.go:224), with FooterData() (branch, the other extensions' statuses), GetContextUsage(), the session's entries for the totals. So hug then also draws what pig draws now: every number there must be the same as pig's own, to the digit, checked side by side in the rig; nothing may vanish ((sub), (auto), CH, the thinking level).
Rules: when the two do not fit on one line with two cells between them, three lines as today. A line never wider than the window: pig exits on one that is. Other extensions' statuses keep a line of their own below. Anything that fails: pig's own footer (SetFooter nil) and SetStatus as today. Members and foreman alike. The cost of drawing: no read of the session file at each frame.
Rig: bash /tmp/j32/start.sh 100x45 (j32bq9's answer says how).

## Depends on

- pst839
## Acceptance
- [ ] ~~Test: two lines at 120 wide, three as today when they do not fit, and no line wider than the window at 40 to 200~~ (not relevant: one line now, see crab's note, crab, 2027-01-02)
- [ ] ~~Side by side in real pig: every number and word equal to pig's own footer~~ (not relevant: Jørgen: the token numbers are not useful; they go, crab, 2027-01-02)
- [ ] Test: a failure gives pig's own three lines back
- [ ] @jhf: sees the subscriptions at the right, and one line more for the text
- [ ] ~~Test: one line at 160 wide, two at 110, never wider than the window at 40 to 200~~ (not relevant: his window is 101 wide: see crab's newest note, crab, 2027-01-02)
- [ ] Side by side in real pig: model, thinking, branch and context tokens equal pig's own
- [ ] Test: the context is counted against the size hug compacts at, and yellow 30k before it
- [ ] Test: one line at 101 wide with the four subscriptions, two at 80, never wider than the window at 20 to 200

## Notes

file:bottom-now.png (50483 bytes, sha256:bf253eaf)

crab, 2 January 2027: CHANGED by Jørgen, same day, on the numbers line: "It tells me how many tokens are sent and received. It is really not actionable at all for me. It tells me we have automatic compaction, really. Haven't we added our own hooks here and we're using anthropic sensible the model and the thinking also sensible."
So the rule 'nothing goes away' falls. What stays is what he can use:
  ~/Projects/hug (main) • crab   context 195k of 256k        Claude ▲11/79% · GPT 0/1% · Kimi ▲0/52% · DeepSeek $93   (anthropic) claude-opus-5-6 • high
ONE line when it fits (about 150 cells; his window has about 195). Else two: folder and subscriptions; then context and model. Else the three parts one below the other. Order of dropping in a narrow window: never the model or the context; the folder is shortened first.
- GONE: ↑ ↓ R W CH, the dollar sum and (sub), (auto). pig's /session still shows tokens and cost: check that it does, and name it in the changelog.
- CONTEXT: the tokens in the context now, of the size at which THIS session is compacted (hug's setting: default 256k, per model, role and member, 0 = never: then of the model's window). Today's '19.5%/1.0M (auto)' is wrong for a hug session: it is pig's own limit, not hug's. Yellow from 30k under the limit: then the answers for the compaction are being made (jfhtt5). A session hug does not compact (no team member): of the model's window.
- The thinking level and model change at once when he switches them.
Check 2 now reads: the model, the thinking, the branch and the context tokens equal pig's own, side by side; the rest is gone on purpose.

crab, 2 January 2027: TIGHTER, Jørgen: "notice that I usually have this width [101 cells]. So you should make it even more compact, writing out context seems you can optimize that showing it more succinct, you can use the same symbol between ... So, I'm wondering if we can reduce the number of sigils. Like you have between the model and high, between anthropic and the model." This is the form, 97 cells:
hug main 🦀 crab · ◕ 76% · opus-5-6 high · Claude ▲11/79% · GPT 0/1% · Kimi ▲0/52% · DeepSeek $93
- ONE sign, ' · ', between the parts, and only a space inside a part. No brackets, no •, no second kind of gap, nothing pushed to the right edge.
- Folder: its last name only (hug, not ~/Projects/hug). Branch: as it is, no brackets; a branch of over 12 cells is cut with '…'.
- Context: a filling circle and the percent of the size at which hug compacts THIS session (○ ◔ ◑ ◕ ●; 100% = compacts). Yellow when the answers are being made. No 'context', no 'k'.
- Model: without the maker's name in front (claude-opus-5-6 -> opus-5-6), no provider: the name says it. A model whose name does not (two providers offer it) keeps the provider, as one word before it.
- Too narrow for one line (under about 97): the subscriptions go to a second line; nothing else changes. Under 45: the branch goes, then the folder; never the context or the model.
His width is 101: the test widths are 101 (one line), 96 and 80 (two lines), 40.
