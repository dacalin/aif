package main

import (
	"fmt"
	"os"
	"runtime"

	"ai-factory/internal/cli"
)

var buildVersion = "dev"

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Printf("aif %s %s/%s\n", buildVersion, runtime.GOOS, runtime.GOARCH)
		return
	}
	os.Exit(cli.Run(os.Args))
}
