// bookshelf-sqlite/cli/parser.go
package cli

import (
	"fmt"
	"strings"
)

type Command struct {
	Name    string
	Args    []string
	Options map[string]string
}

func ParseCommand(args []string) (*Command, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("no command provided")
	}

	cmd := &Command{
		Name:    args[0],
		Options: make(map[string]string),
	}

	for i := 1; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "--") {
			parts := strings.SplitN(arg[2:], "=", 2)
			if len(parts) == 2 {
				cmd.Options[parts[0]] = parts[1]
			} else {
				cmd.Options[parts[0]] = "true"
			}
		} else {
			cmd.Args = append(cmd.Args, arg)
		}
	}

	return cmd, nil
}
