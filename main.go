package main

import "github.com/AlexanderGrooff/mermaid-ascii/cmd"

// Set by the release build: -ldflags "-X main.version=... -X main.commit=...
// -X main.date=...", goreleaser's default.
var version, commit, date string

func main() {
	cmd.SetVersion(version, commit, date)
	cmd.Execute()
}
