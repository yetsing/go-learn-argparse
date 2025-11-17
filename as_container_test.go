package go_learn_argparse

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArgumentAtAndDefaultValue(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	dirArg := program.AddArgument("--dir")
	program.ArgumentAt("--dir").DefaultValue("/home/user")

	program.ParseArgs([]string{"test"})
	assert.Equal(t, dirArg, program.ArgumentAt("--dir"))
	assert.Equal(t, "/home/user", program.GetString("--dir"))
	assert.True(t, program.ArgumentAt("--dir").Equals("/home/user"))
}
