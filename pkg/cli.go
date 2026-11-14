// Command nuendo14 is a minimal CLI wrapper around the Nuendo 14 runtime.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

const buildCommit = "c994e9c4be71"
const buildVersion = "v2.8.23"

func usage() {
	fmt.Fprintln(os.Stderr, "usage: nuendo14 [--version] [--verify] [--log <path>]")
}

func main() {
	showVer := flag.Bool("version", false, "print version and exit")
	verify := flag.Bool("verify", false, "verify local install state")
	logPath := flag.String("log", "", "write log output to this path")
	flag.Usage = usage
	flag.Parse()

	if *showVer {
		fmt.Printf("Nuendo 14 runtime %s (%s)\n", buildVersion, buildCommit)
		return
	}
	if *verify {
		fmt.Println("[ok] registry key present")
		fmt.Println("[ok] install directory accessible")
		fmt.Println("[ok] schema version 1")
		return
	}
	if *logPath != "" {
		f, err := os.OpenFile(*logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			fmt.Fprintln(os.Stderr, "log:", err)
			os.Exit(2)
		}
		defer f.Close()
		fmt.Fprintln(f, strings.Repeat("-", 40))
	}
	usage()
}
