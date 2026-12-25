// mkarchive writes a release archive that depends only on its content
// (a4mcvd; see internal/archive): mkarchive OUT NAME DIR packs the files
// below DIR inside the folder NAME, as OUT (.zip, else .tar.gz).
package main

import (
	"fmt"
	"os"

	"github.com/veridit/hug/internal/archive"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: mkarchive OUT NAME DIR\nfix: go run ./cmd/mkarchive dist/hug_1.0.0_linux_amd64.tar.gz hug_1.0.0_linux_amd64 /path/to/files")
		os.Exit(2)
	}
	if err := archive.Write(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintf(os.Stderr, "mkarchive: %v\nfix: check that DIR holds only files and folders\n", err)
		os.Exit(1)
	}
}
