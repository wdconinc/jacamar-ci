package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

func main() {
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("requires single toml file specified as argument")
	}

	contents, err := ioutil.ReadFile(filepath.Clean(flag.Arg(0)))
	if err != nil {
		log.Fatal("failed to load configuration: ", err)
	}

	options, err := configure.LoadContents(string(contents))
	if err != nil {
		log.Fatal("failed to load contents: ", err)
	}

	encoded, err := configure.Encode(options)
	if err != nil {
		log.Fatal("failed to encoded options, ", err)
	}

	fmt.Println(encoded)
}
