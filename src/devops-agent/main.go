package main

import (
	"flag"
	"fmt"
)

// Set by the container build with -ldflags.
var revision = "dev"

func main() {
	version := flag.Bool("version", false, "print the build revision")
	flag.Parse()
	if *version {
		fmt.Println("devops-agent", revision)
		return
	}
	flag.Usage()
}
