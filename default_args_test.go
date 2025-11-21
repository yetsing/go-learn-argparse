package go_learn_argparse

import (
	"fmt"
	"testing"
)

func TestIncludeAllDefaultArguments(t *testing.T) {
	parser := NewArgumentParser(
		ArgumentParserWithProgramName("test"))
	helpMsg := parser.help()
	fmt.Println(helpMsg)
}
