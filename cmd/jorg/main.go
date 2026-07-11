package main

import (
	"fmt"
	"os"

	"github.com/corruptmemory/go-org-mode/org"
)

func main() {
	if len(os.Args) != 4 || os.Args[1] != "dump" || os.Args[2] != "--canonical" {
		usage()
		os.Exit(2)
	}

	data, err := os.ReadFile(os.Args[3])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	doc := org.ParseDocument(string(data))
	fmt.Println(org.DumpCanonical(doc))
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: jorg dump --canonical <file.org>")
}
