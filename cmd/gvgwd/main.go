// gvgwd is the gvgw server daemon.
//
// In v1.0 it accepts QUIC connections on UDP/443 (and TCP/443 fallback) from
// gvgw-proxyd instances, authenticates them via mTLS + API key, and forwards
// tunneled traffic to authorized targets.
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
		fmt.Printf("gvgwd %s\n", version.String())
		return
	}

	fmt.Fprintln(os.Stderr, "gvgwd: not yet implemented; see V1_0_NOTES.md for roadmap")
	os.Exit(1)
}
