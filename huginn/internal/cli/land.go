package cli

import "context"

// runLand is hug land ID [ID...] (tcarja). Not built yet.
func (a *App) runLand(ctx context.Context, f flags) (Reply, error) {
	return nil, &OperationError{Problem: "hug land is not built yet", Fix: "hug task show tcarja"}
}
