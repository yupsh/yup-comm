// Command yup-comm compares two sorted files.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-comm"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `comm [OPTION]... FILE1 FILE2

Compare sorted files FILE1 and FILE2 line by line.
When FILE1 or FILE2 (not both) is -, read standard input.

With no options, produce three-column output. Column one contains
lines unique to FILE1, column two contains lines unique to FILE2,
and column three contains lines common to both files.`

func program() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "comm",
		Summary:  "compare two sorted files line by line",
		Synopsis: synopsis,
		Build:    build,
		Least:    2,
		Most:     2,
		Flags: []cli.Flag[command.Settings]{
			cli.Bool(
				"suppress-column-1",
				"1",
				"suppress column 1 (lines unique to FILE1)",
				command.CommSuppressColumn1,
			),
			cli.Bool(
				"suppress-column-2",
				"2",
				"suppress column 2 (lines unique to FILE2)",
				command.CommSuppressColumn2,
			),
			cli.Bool(
				"suppress-column-3",
				"3",
				"suppress column 3 (lines common to both files)",
				command.CommSuppressColumn3,
			),
		},
	}
}

// build compares the two files that the operands name.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	second := inv.File(cli.Operand(inv.Operands[1]))
	return inv.File(cli.Operand(inv.Operands[0])), command.Comm(second, inv.Options...), nil
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
