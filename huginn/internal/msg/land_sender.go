package msg

// LandSender is who hug land's message to its caller is from: hug speaks,
// as hug team run does for a poke, so the caller's session need not be
// running hug msg (1tym83).
const LandSender = "hug land"

// SendLand tells to, about task taskID, as LandSender from folder.
func (e Env) SendLand(folder, to, taskID, text string) error {
	_, err := e.sendAs(LandSender, folder, to, taskID, text)
	return err
}
