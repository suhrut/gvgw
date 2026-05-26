// gvgwctl is the gvgw admin CLI.
//
// Used for administration of users, devices, API keys, ACL rules, and
// audit log queries against a gvgwd instance. Talks to gvgwd over the
// same HTTP/3 admin API used by other clients, just with admin scope.
//
// Status: skeleton — implementation lands incrementally. See V1_0_NOTES.md
// and docs/protocol/v1.md for the design.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/suhrut/gvgw/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("gvgwctl %s\n", version.String())
		return
	}

	fmt.Fprintln(os.Stderr, "gvgwctl: not yet implemented; see V1_0_NOTES.md for roadmap")
	os.Exit(1)
}
