package msg

import (
	"errors"
	"io"
	"strings"
)

// LandSender is who hug land's message to its caller is from.
const LandSender = "hug land"

// SendLand tells to about task taskID from folder.
func (e Env) SendLand(folder, to, taskID, text string) error {
	var errb strings.Builder
	if code := Main(e, []string{"send", to, text, "--task", taskID}, io.Discard, &errb); code != 0 {
		return errors.New(strings.TrimSpace(errb.String()))
	}
	return nil
}
