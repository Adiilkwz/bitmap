package parser

import (
	"bitmap/internal_old/config"
	"strings"
)

func ParseArgs(args []string) (*config.CommandArgs, error) {
	cmdArgs := &config.CommandArgs{}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		cmdArgs.Positional = append(cmdArgs.Positional, strings.Trim(arg, "\"'"))
	}
	return cmdArgs, nil
}
