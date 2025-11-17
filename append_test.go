package go_learn_argparse

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAppendSimple(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("--dir").Append()
	program.ParseArgs([]string{"test", "--dir", "./Docs"})
	result := program.GetString("--dir")
	assert.Equal(t, "./Docs", result)
}

func TestAppendTwoParameter(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("--dir").Append()
	program.ParseArgs([]string{"test", "--dir", "./Docs", "--dir", "./Src"})
	result := program.GetStringSlice("--dir")
	assert.Equal(t, 2, len(result))
	assert.Equal(t, "./Docs", result[0])
	assert.Equal(t, "./Src", result[1])
}

func TestAppendTwoInt(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("--factor").Append().Integer()
	program.ParseArgs([]string{"test", "--factor", "2", "--factor", "5"})
	result := program.GetIntSlice("--factor")
	assert.Equal(t, 2, len(result))
	assert.Equal(t, 2, result[0])
	assert.Equal(t, 5, result[1])
}

func TestAppendDefaultValue(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	expected := []string{"./Src", "./Imgs"}
	program.AddArgument("--dir").DefaultValue(expected).Append()
	program.ParseArgs([]string{"test"})
	result := program.GetStringSlice("--dir")
	assert.Equal(t, expected, result)
}
