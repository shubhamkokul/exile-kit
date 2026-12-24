// Command exile shows your Path of Exile 2 stash, sorted by slot and priced.
package main

import (
	"os"

	"github.com/shubhamkokul/exile-kit/internal/cli"
)

func main() { os.Exit(cli.Run(os.Args[1:])) }
