// Command tzc converts dated times and time windows from a home timezone into
// one or more target timezones.
package main

import (
	"os"
	_ "time/tzdata"

	"github.com/rafrdz/tzc/cmd"
)

func main() {
	os.Exit(cmd.Execute())
}
