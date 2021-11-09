package main

import (
	"os"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/cmd/jacamar"
)

func main() {
	jacamar.Start(arguments.Resolve(false))

	os.Exit(0)
}
