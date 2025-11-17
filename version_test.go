package go_learn_argparse

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrintVersion(t *testing.T) {
	var buf bytes.Buffer
	program := NewArgumentParser(
		ArgumentParserWithProgramName("cli-test"),
		ArgumentParserWithVersion("1.9.0"),
		ArgumentParserWithExitOnDefaultArguments(false),
		ArgumentParserWithOutput(&buf),
	)
	program.ParseArgs([]string{"test", "--version"})
	assert.Equal(t, "1.9.0\n", buf.String())
}

func TestDisableDefaultVersion(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"),
		ArgumentParserWithVersion("1.0"),
		ArgumentParserWithDefaultArguments(DefaultArgumentsHelp),
	)

	assert.PanicsWithValue(t, "Unknown argument: --version", func() {
		program.ParseArgs([]string{"test", "--version"})
	})
}

func TestReplaceDefaultVersion(t *testing.T) {
	version := "3.1415"
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"),
		ArgumentParserWithVersion(version),
		ArgumentParserWithDefaultArguments(DefaultArgumentsHelp),
	)
	var buf bytes.Buffer
	program.AddArgument("-v", "--version").
		Action(func(a string) { buf.WriteString(version) }).
		DefaultValue(true).
		ImplicitValue(false).
		NArgs1(0)
	program.ParseArgs([]string{"test", "--version"})
	assert.Equal(t, "3.1415", buf.String())
}
