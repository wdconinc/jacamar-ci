//go:build linux

package main

import (
	"log"

	libseccomp "github.com/seccomp/libseccomp-golang"
)

func SeccompExpansion(filter *libseccomp.ScmpFilter, stage string) error {
	log.Panicln("Panic!")
	return nil
}
