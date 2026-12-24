package agents

// Pick is hug's choice of a name for the session id (je6dqa): the list's
// name at fnv32(id) mod len, else the next one, free reporting whether a
// name is taken. "" when the whole list is held. STUB: red tests first.
func Pick(id string, free func(string) bool) string { return "" }

// Reserved says name is the name of an app or a model family, which every
// session of it shares, and which kind ("app" or "model") it is. STUB.
func Reserved(name string) (kind string, ok bool) { return "", false }

// List is the names hug picks from. STUB.
var List []string
