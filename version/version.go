// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Package version is the release a binary was built as.
package version

import (
	"fmt"
	"os"
	"runtime"

	"github.com/syksu/tsubasa/crypto"
	"github.com/syksu/tsubasa/internal/fec"
)

// Version is the release as a semantic version. This repository is
// self-maintained; it was rebased onto upstream 313.90 for 1.1.0.
//
//	go build -ldflags "-X github.com/syksu/tsubasa/version.Version=1.1.0" ./cmd/...
//
// What two ends need in common is still what they settle in the handshake
// (crypto.Version and the capabilities), not this.
var Version = "1.1.0"

// String is the line a command prints for -version. Its last item is what does
// the error correction's arithmetic on this processor (gfni512, gfni, avx2,
// ssse3, neon-pmull, neon, or table when none of them is there).
func String(command string) string {
	return fmt.Sprintf("%s %s (wire protocol %d; %s %s/%s; fec %s)", command, Version, crypto.Version, runtime.Version(), runtime.GOOS, runtime.GOARCH, fec.Kernel())
}

// Print writes String(command) to standard output.
func Print(command string) { fmt.Fprintln(os.Stdout, String(command)) }
