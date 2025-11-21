package go_learn_argparse

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestListOfArguments(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("input").NArgs1(2)

	program.ParseArgs([]string{"test", "rocket.mesh", "thrust_profile.csv"})

	inputs := program.GetStringSlice("input")
	assert.Equal(t, 2, len(inputs))
	assert.Equal(t, "rocket.mesh", inputs[0])
	assert.Equal(t, "thrust_profile.csv", inputs[1])
}

func TestListOfArgumentsWithDefaultValues(t *testing.T) {
	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("--input").DefaultValue([]int{1, 2, 3, 4, 5}).NArgs1(5)

	program.ParseArgs([]string{"test"})

	inputs := program.GetIntSlice("--input")
	assert.Equal(t, []int{1, 2, 3, 4, 5}, inputs)
}

func TestListOfArgumentsAndSaveInObject(t *testing.T) {
	type ConfigManager struct {
		files []string
	}

	configManager := &ConfigManager{}

	program := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	program.AddArgument("--input_files").NArgs1(2).Actionv(func(a string) interface{} {
		configManager.files = append(configManager.files, a)
		return a
	})
	program.ParseArgs([]string{"test", "--input_files", "config.xml", "system.json"})

	assert.Equal(t, []string{"config.xml", "system.json"}, program.GetStringSlice("--input_files"))
	assert.Equal(t, []string{"config.xml", "system.json"}, configManager.files)
}
