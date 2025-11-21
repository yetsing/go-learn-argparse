package go_learn_argparse

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCompoundToggleArgumentsWithImplicitValues(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("-a").Flag()
	program.AddArgument("-u").Flag()
	program.AddArgument("-x").Flag()

	program.ParseArgs([]string{"./test.exe", "-aux"})
	assert.True(t, program.GetBool("-a"))
	assert.True(t, program.GetBool("-u"))
	assert.True(t, program.GetBool("-x"))
}

func TestCompoundToggleArgumentsWithImplicitValuesAndNArgs(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("-a").Flag()
	program.AddArgument("-b").Flag()
	program.AddArgument("-c").NArgs1(2).Float()
	program.AddArgument("--input_files").NArgs1(3)

	program.ParseArgs([]string{"./test.exe", "-abc", "3.14", "2.718", "--input_files",
		"a.txt", "b.txt", "c.txt"})
	assert.True(t, program.GetBool("-a"))
	assert.True(t, program.GetBool("-b"))

	c := program.GetFloatSlice("-c")
	assert.Equal(t, 2, len(c))
	assert.Equal(t, 3.14, c[0])
	assert.Equal(t, 2.718, c[1])

	inputFiles := program.GetStringSlice("--input_files")
	assert.Equal(t, 3, len(inputFiles))
	assert.Equal(t, "a.txt", inputFiles[0])
	assert.Equal(t, "b.txt", inputFiles[1])
	assert.Equal(t, "c.txt", inputFiles[2])
}

func TestCompoundToggleArgumentsWithImplicitValuesAndNArgsAndOther(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("-a").Flag()
	program.AddArgument("-b").Flag()
	program.AddArgument("-c").NArgs1(2).Float()
	program.AddArgument("--input_files").NArgs1(3)

	assert.Panics(t, func() {
		program.ParseArgs([]string{"./test.exe", "1", "-abc", "3.14", "2.718", "2",
			"--input_files", "a.txt", "b.txt", "c.txt", "3"})
	})
}

func TestOutOfOrderCompoundArguments(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("-a").Flag()
	program.AddArgument("-b").Flag()
	program.AddArgument("-c").NArgs1(2).Float()

	program.ParseArgs([]string{"./main", "-cab", "3.14", "2.718"})
	assert.True(t, program.GetBool("-a"))
	assert.True(t, program.GetBool("-b"))
	assert.Equal(t, []float64{3.14, 2.718}, program.GetFloatSlice("-c"))
}

func TestOutOfOrderCompoundArguments2(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("-a").Flag()
	program.AddArgument("-b").Flag()
	program.AddArgument("-c").NArgs1(2).DefaultValue([]float64{0.0, 0.0}).Float()

	program.ParseArgs([]string{"./main", "-cb"})
	assert.False(t, program.GetBool("-a"))
	assert.True(t, program.GetBool("-b"))
	assert.Equal(t, []float64{0.0, 0.0}, program.GetFloatSlice("-c"))
}
