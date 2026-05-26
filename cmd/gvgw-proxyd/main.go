// gvgw-proxyd is the gvgw proxy daemon.
//
// Runs on user devices, LAN bridges, or in k8s pods. Opens a persistent
// outbound QUIC connection to gvgwd, accepts local clients via Unix socket
// (or named pipe on Windows), tunnels their traffic through.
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
		fmt.Printf("gvgw-proxyd %s\n", version.String())
		return
	}

	fmt.Fprintln(os.Stderr, "gvgw-proxyd: not yet implemented; see V1_0_NOTES.md for roadmap")
	os.Exit(1)
}
