package go_learn_argparse

import (
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestActionReturnDefaultValue(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("input").DefaultValue("bar").Actionv(func(a string) interface{} {
		choices := []string{"foo", "bar", "baz"}
		if slices.Contains(choices, a) {
			return a
		}
		return "bar"
	})

	program.ParseArgs([]string{"test", "fez"})
	assert.Equal(t, "bar", program.GetString("input"))
}

func TestActionReturnNothing(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	pressed := false

	program.AddArgument("button").Action(func(a string) {
		pressed = true
	})

	assert.Equal(t, false, pressed)

	program.ParseArgs([]string{"test", "ignored"})
	assert.Equal(t, true, pressed)
}

func TestActionReturnNothingWithDefaultValue(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	pressed := false

	program.AddArgument("button").Action(func(a string) {
		pressed = true
	}).DefaultValue(42)

	assert.Equal(t, false, pressed)

	program.ParseArgs([]string{"test", "ignored"})
	assert.Equal(t, true, pressed)
	assert.Equal(t, 42, program.GetInt("button"))
}

func TestActionOnNArgsAny(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("sum"))

	result := 0
	program.AddArgument("all").NArgsp(NArgsPatternAny).Action(func(a string) {
		i, err := strconv.Atoi(a)
		if err != nil {
			panic(err)
		}
		result += i
	})

	program.ParseArgs([]string{"sum", "42", "100", "-3", "-20"})
	assert.Equal(t, 119, result)
}

func TestActionOnRemainingArguments(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("concat"))

	result := ""
	program.AddArgument("all").Remaining().Action(func(a string) {
		result += a
	})

	program.ParseArgs([]string{"concat", "a", "-b", "-c", "--d"})
	assert.Equal(t, "a-b-c--d", result)
}

func TestActionOnParameterlessOptionalArguments(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))

	count := 0
	program.AddArgument("-V", "--verbose").Action(func(a string) { count++ }).
		Append().DefaultValue(false).ImplicitValue(true).NArgs1(0)

	program.ParseArgs([]string{"test", "-VVVV"})
	assert.True(t, program.GetBool("-V"))
	assert.Equal(t, 4, count)
}

func TestActionWithMultipleActions(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))

	count := 0
	program.AddArgument("-V", "--verbose").
		Action(func(a string) { count++ }).
		Action(func(a string) { count++ }).
		Append().
		DefaultValue(false).ImplicitValue(true).NArgs1(0)

	program.ParseArgs([]string{"test", "-V"})
	assert.True(t, program.GetBool("-V"))
	assert.Equal(t, 2, count)
}
