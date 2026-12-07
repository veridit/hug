package project

import "github.com/veridit/hug/internal/clientroot"

// SourceClient resolves a non-native source file's physical client provenance.
// Resolve the file itself before its directory, including file symlinks, so
// recall and owner-side analysis agree on the effective scope.
func SourceClient(path string) (string, error) {
	client, _, err := SourceClientRoot(path)
	return client, err
}

// ClientRoot walks cwd's physical ancestors for the nearest .muninn/client
// (clientroot.Find: the one rule memory and messages share).
func ClientRoot(cwd string) (name, root string, err error) { return clientroot.Find(cwd) }
