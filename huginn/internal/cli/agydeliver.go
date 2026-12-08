package cli

import (
	"context"
	"errors"
)

// AgyItem is one item DeliverPendingAgy hands to an Antigravity
// conversation at its turn's start: "ID kind N" and the message the hook
// injects.
type AgyItem struct {
	Item    string
	Message string
}

// DeliverPendingAgy is an Antigravity conversation's names picking up, at
// its turn's start, what could not reach them live (sqrsna): the items
// waiting for each name in the harness-neutral pending folder and in the
// jcode homes', still owed (Document.OwedTo, under the board's turn). It
// records "delivered to NAME (agy:CONV): at its turn's start" and, as the
// hook puts the message in the conversation itself, "acknowledged by
// NAME". It returns the messages for the hook to inject.
func DeliverPendingAgy(ctx context.Context, base, conv string, names, jcodeHomes []string) ([]AgyItem, error) {
	return nil, errors.New("not built")
}

// AcknowledgeAgy is hug's hook in Antigravity conversation conv: each item
// hug delivered to it (its inbox) whose token a SYSTEM_MESSAGE or
// USER_INPUT step of transcript holds is acknowledged by its name.
func AcknowledgeAgy(ctx context.Context, base, conv, transcript string) ([]string, error) {
	return nil, errors.New("not built")
}
