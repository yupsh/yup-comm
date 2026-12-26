package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"s1": "a 1\nb 2\n",
		"s2": "a 9\nc 8\n",
	}, []clitest.Case{
		{Args: []string{"s1", "s2"}, Stdin: stdin, Stdout: "a 1\n\ta 9\nb 2\n\tc 8\n"},
		{Args: []string{"-1", "s1", "s2"}, Stdin: stdin, Stdout: "a 9\nc 8\n"},
		{Args: []string{"-2", "s1", "s2"}, Stdin: stdin, Stdout: "a 1\nb 2\n"},
		{Args: []string{"-3", "s1", "s2"}, Stdin: stdin, Stdout: "a 1\n\ta 9\nb 2\n\tc 8\n"},
		{Args: []string{"-", "s2"}, Stdin: "a 9", Stdout: "\t\ta 9\n\tc 8\n"},
		{Args: []string{"s1"}, Stdin: stdin, Stderr: "missing operand", Status: 1},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
