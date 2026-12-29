// Command o-csv-v3 is a dual-host format-preserving modal CSV/TSV/PSV workspace on ofam.dev/ochazuke-v3.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"ofam.dev/o-csv-v3/app"
	ochazuke "ofam.dev/ochazuke-v3"
)

const scratchCSV = `id,status,owner,note
1,paid,alice,initial order
2,failed,bob,
3,failed,carol,
4,paid,alice,rush delivery
`

func main() {
	brightAPI := flag.Bool("bright-api", false, "serve Wave 4 Bright Extension Page JSON-RPC over stdio")
	flag.Parse()

	path := ""
	raw := scratchCSV
	if flag.NArg() > 0 {
		path = flag.Arg(0)
		b, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				raw = "col1,col2\n,\n"
			} else {
				fmt.Fprintf(os.Stderr, "o-csv-v3: %v\n", err)
				os.Exit(1)
			}
		} else {
			raw = string(b)
		}
	} else if stat, err := os.Stdin.Stat(); err == nil && (stat.Mode()&os.ModeCharDevice) == 0 {
		if b, err := io.ReadAll(os.Stdin); err == nil && len(b) > 0 {
			raw = string(b)
		}
	}

	ws := app.New(path, raw)
	ctx := context.Background()
	var err error
	if *brightAPI {
		err = ochazuke.ServeBright(ctx, ws, os.Stdin, os.Stdout)
	} else {
		err = ochazuke.RunStandalone(ctx, ws, ochazuke.RunOptions{Mouse: true})
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "o-csv-v3: %v\n", err)
		os.Exit(1)
	}
}
