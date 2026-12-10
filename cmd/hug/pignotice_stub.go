package main

import sdk "github.com/modelcontextprotocol/go-sdk/mcp"

// pigExtensionNotice: fail-first stub for 0971dm (adds nothing yet).
func pigExtensionNotice(getenv func(string) string, parent func() int) sdk.Middleware {
	return func(next sdk.MethodHandler) sdk.MethodHandler { return next }
}
