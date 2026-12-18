//go:build !windows

package cli

func enableTerminal() (func(), bool) { return func() {}, true }
