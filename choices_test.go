package go_learn_argparse

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestZeroChoices(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	assert.PanicsWithValue(t, "Zero choices provided", func() {
		program.AddArgument("color").Choices()
	})
}

func TestChoices(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("color").Choices("red", "green", "blue")

	program.ParseArgs([]string{"test", "red"})
}

func TestChoicesAndOtherPositionalArgument(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("--input").DefaultValue("baz").Choices("foo", "bar", "baz")
	program.AddArgument("--value").Integer().DefaultValue(0)

	program.ParseArgs([]string{"test", "--input", "foo", "--value", "1"})
	assert.Equal(t, "foo", program.GetString("--input"))
	assert.Equal(t, 1, program.GetInt("--value"))
}

func TestChoicesNArgsAndOtherPositionalArgument(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("--input").DefaultValue("baz").Choices("foo", "bar", "baz").NArgs1(2)
	program.AddArgument("--value").Integer().DefaultValue(0)

	program.ParseArgs([]string{"test", "--input", "foo", "bar", "--value", "1"})
	assert.Equal(t, []string{"foo", "bar"}, program.GetStringSlice("--input"))
	assert.Equal(t, 1, program.GetInt("--value"))
}

func TestChoicesAndInvalidDefaultValue(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("color").DefaultValue("yellow").Choices("red", "green", "blue")

	assert.PanicsWithValue(
		t,
		"Invalid default value \"yellow\" - allowed options: {red, green, blue}",
		func() { program.ParseArgs([]string{"test"}) })
}

func TestChoicesAndInvalidArgument(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("color").Choices("red", "green", "blue")

	assert.PanicsWithValue(t, "Invalid argument \"red2\" - allowed options: {red, green, blue}", func() {
		program.ParseArgs([]string{"test", "red2"})
	})
}

func TestChoicesAndMultipleArguments(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("color").NArgs1(2).Choices("red", "green", "blue")

	program.ParseArgs([]string{"test", "red", "green"})
	assert.Equal(t, []string{"red", "green"}, program.GetStringSlice("color"))
}

func TestChoicesAndOneInvalidArgument(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("color").NArgs1(2).Choices("red", "green", "blue")

	assert.PanicsWithValue(t, "Invalid argument \"green2\" - allowed options: {red, green, blue}", func() {
		program.ParseArgs([]string{"test", "red", "green2"})
	})
}

func TestIntegerChoices(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("indices").NArgs1(2).ChoicesInt(1, 2, 3, 4, 5)

	program.ParseArgs([]string{"test", "1", "2"})
}

func TestIntegerChoicesAndNotInChoices(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("indices").NArgs1(2).ChoicesInt(1, 2, 3, 4, 5)

	assert.PanicsWithValue(t, "Invalid argument \"6\" - allowed options: {1, 2, 3, 4, 5}", func() {
		program.ParseArgs([]string{"test", "6", "7"})
	})
}

func TestIntegerChoicesAndMinRange(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("indices").NArgs2(1, 3).ChoicesInt(1, 2, 3, 4, 5)

	program.ParseArgs([]string{"test", "1"})
	assert.Equal(t, []string{"1"}, program.GetStringSlice("indices"))
}

func TestChoicesAndMultipleArgumentsRange(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("--foo")
	program.AddArgument("--bar").NArgs2(1, 3).Choices("a", "b", "c")

	program.ParseArgs([]string{"test", "--bar", "a", "b", "--foo", "x"})
	assert.Equal(t, []string{"a", "b"}, program.GetStringSlice("--bar"))
	assert.Equal(t, []string{"x"}, program.GetStringSlice("--foo"))
}

func TestIntegerChoicesAndMaxRange(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("indices").NArgs2(2, 3).ChoicesInt(1, 2, 3, 4, 5)

	program.ParseArgs([]string{"test", "3", "4", "5"})
	assert.Equal(t, []string{"3", "4", "5"}, program.GetStringSlice("indices"))
}

func TestChoicesAndMultipleArgumentsInvalid(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("--foo")
	program.AddArgument("--bar").NArgs2(1, 3).Choices("a", "b", "c")

	assert.PanicsWithValue(t, "Invalid argument \"d\" - allowed options: {a, b, c}", func() {
		program.ParseArgs([]string{"test", "--bar", "d", "--foo", "x"})
	})
}
