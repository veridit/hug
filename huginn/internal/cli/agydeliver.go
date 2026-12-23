package cli

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/agylive"
	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/internal/datadir"
	"github.com/veridit/hug/internal/env"
)

// Antigravity (sqrsna): a conversation is one more place a name can be
// live (anrxa8: still one recipient). hug knows a conversation's Language
// Server only from a hug command run in an agy shell, whose environment
// has it (ANTIGRAVITY_CONVERSATION_ID, _LS_ADDRESS, _CSRF_TOKEN); it keeps
// that in 0600 runtime state under <hug data dir>/antigravity/ and nowhere
// else, and counts the conversation live only when the server answers for
// it (agylive.Check).

// agyDir is hug's Antigravity state folder: AgyDir when set, else
// <hug data dir>/antigravity; in a test binary only under a HUG_HOME the
// test set, so a test never reaches the machine's own.
func (a *App) agyDir() string {
	if a.AgyDir != "" {
		return a.AgyDir
	}
	if testing.Testing() && a.getenv(env.Home) == "" {
		return ""
	}
	return AgyBase(a.getenv)
}

// AgyBase is hug's Antigravity state folder as getenv sees the
// environment: <hug data dir>/antigravity.
func AgyBase(getenv func(string) string) string {
	if getenv == nil {
		getenv = env.Get
	}
	return filepath.Join(datadir.Dir(getenv), "antigravity")
}

// bindAgy records, when this command runs in an agy shell, the
// conversation and its server under the name it runs as (crab ruling 1:
// every hug task command, not only take). It never fails a command: a
// binding hug cannot write is one it does not have.
func (a *App) bindAgy(f flags) {
	base := a.agyDir()
	if base == "" {
		return
	}
	b, ok := agylive.FromEnv(a.getenv)
	if !ok {
		return
	}
	// The name it runs as, never the model: every conversation of a model
	// shares that (grw097, crab ruling a). A command with no name binds
	// the server only.
	name := strings.TrimSpace(f.get("as"))
	if name == "" {
		name = strings.TrimSpace(a.getenv(env.User))
	}
	agylive.Bind(base, b, name)
}

// deliverAgy hands msg to name's live Antigravity conversation in the
// board's repository (in, 1kgdex): found is false when no conversation is
// bound to name.
func (a *App) deliverAgy(name, msg string, it harness.InboxItem, in func(string) bool) (found bool, session, via, reason string) {
	base := a.agyDir()
	if base == "" {
		return false, "", "", ""
	}
	found, conv, via, reason := agylive.Deliver(context.Background(), base, name, inboxFile(it), msg, it, in)
	if found && reason == "" {
		return true, "agy:" + conv, via, ""
	}
	return found, "", "", reason
}

// AgyItem is one item DeliverPendingAgy hands to an Antigravity
// conversation at its turn's start: "ID kind N" and the message the hook
// injects.
type AgyItem struct {
	Item    string
	Message string
}

// JcodeHomes are the jcode homes on this machine (none in a test binary),
// for an Antigravity conversation picking up what waits there too.
func JcodeHomes() []string {
	return (&App{}).jcodeHomes()
}

// DeliverPendingAgy is an Antigravity conversation's names picking up, at
// its turn's start, what could not reach them live (sqrsna): the items
// waiting for each name in the harness-neutral pending folder and in the
// jcode homes', still owed (Document.OwedTo, under the board's turn). It
// records "delivered to NAME (agy:CONV): at its turn's start" and, as the
// hook puts the message in the conversation itself, "acknowledged by
// NAME". It returns the messages for the hook to inject.
func DeliverPendingAgy(ctx context.Context, base, conv string, names, jcodeHomes []string) ([]AgyItem, error) {
	if !agylive.ValidID(conv) {
		return nil, nil
	}
	homes := append([]string{harness.NeutralPendingHome(base)}, jcodeHomes...)
	// Only an item of a board this conversation works in (1kgdex): the
	// folder hug's hook saw, recorded before this runs at a turn's start.
	b, _ := agylive.Load(base, conv)
	var out []AgyItem
	seen := map[string]bool{}
	for _, name := range names {
		name = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(name), "@"))
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		for _, home := range homes {
			if home == "" {
				continue
			}
			items, files := harness.Pending(home, name)
			for i, it := range items {
				if !harness.InRepo(b.Cwd, it.Board) {
					continue // for the name's session in that board's repository
				}
				got, err := deliverPendingAgyItem(ctx, conv, it)
				if err != nil {
					return out, err
				}
				if got != nil {
					out = append(out, *got)
				}
				// Delivered now, or by someone else: owed to nobody here.
				if got != nil || !stillOwed(ctx, it) {
					os.Remove(files[i])
				}
			}
		}
	}
	return out, nil
}

// deliverPendingAgyItem records one pending item as delivered to conv and
// acknowledged, under the board's turn; nil when it was not owed.
func deliverPendingAgyItem(ctx context.Context, conv string, it harness.InboxItem) (*AgyItem, error) {
	a := &App{Cwd: it.Board, In: strings.NewReader(""), Out: io.Discard, Err: io.Discard}
	s, err := a.open(ctx)
	if err != nil {
		return nil, err
	}
	defer s.c.Close()
	release := s.turn()
	defer release()
	s.s.Invalidate()
	d, err := s.s.Get(it.Task)
	if err != nil {
		return nil, nil // the task is gone
	}
	item := task.Item{Kind: it.Kind, N: it.N}
	if !d.OwedTo(item, it.To) {
		return nil, nil
	}
	by, text := "", ""
	var answer *task.Answer
	var targets []targetRef
	switch it.Kind {
	case "request":
		for _, q := range d.Task.Requests {
			if q.N == it.N {
				by, text = q.By, q.Text
			}
		}
		if ts, e := s.s.Tasks(); e == nil {
			targets = requestTargets(ts, d.Task, it.N)
		}
	case "answer":
		if answer = d.AnswerN(it.N); answer != nil {
			by, text = answer.By, answer.Text
		}
	}
	it.Token = newToken(d.Task.ID, item)
	msg := itemMessage(it.Board, d.Task, item, by, text, answer, it.Token, targets, it.To, it.Missed, task.MemberLanding(d, s.r.Dir, it.To))
	if _, err = s.s.DeliveredVia(d.Task.ID, item, it.To, "agy:"+conv, "at its turn's start", ""); err != nil {
		return nil, err
	}
	if _, err = s.s.Acknowledge(d.Task.ID, item, it.To); err != nil {
		return nil, err
	}
	if err = s.commit("hug task " + item.Name() + " on " + d.Task.ID + " delivered to " + it.To + " at its agy turn's start"); err != nil {
		return nil, err
	}
	return &AgyItem{Item: d.Task.ID + " " + item.Name(), Message: msg}, nil
}

// AcknowledgeAgy is hug's hook in Antigravity conversation conv: each item
// hug delivered to it (its inbox) whose token a SYSTEM_MESSAGE or
// USER_INPUT step of transcript holds is acknowledged by its name.
func AcknowledgeAgy(ctx context.Context, base, conv, transcript string) ([]string, error) {
	files := agylive.Inbox(base, conv)
	if len(files) == 0 || transcript == "" {
		return nil, nil
	}
	items := map[string]harness.InboxItem{}
	var tokens []string
	for p, b := range files {
		var it harness.InboxItem
		if json.Unmarshal(b, &it) != nil || it.Token == "" || it.Board == "" {
			continue
		}
		items[p] = it
		tokens = append(tokens, it.Token)
	}
	seen := agylive.TranscriptHas(transcript, tokens)
	var acked []string
	for p, it := range items {
		if !seen[it.Token] {
			continue
		}
		a := &App{Cwd: it.Board, In: strings.NewReader(""), Out: io.Discard, Err: io.Discard}
		s, err := a.open(ctx)
		if err != nil {
			return acked, err
		}
		release := s.turn()
		s.s.Invalidate()
		item := task.Item{Kind: it.Kind, N: it.N}
		_, err = s.s.Acknowledge(it.Task, item, it.To)
		if err == nil {
			err = s.commit("hug task " + item.Name() + " on " + it.Task + " acknowledged by " + it.To)
		}
		release()
		s.c.Close()
		if err != nil {
			return acked, err
		}
		os.Remove(p)
		acked = append(acked, it.Task+" "+item.Name())
	}
	return acked, nil
}
