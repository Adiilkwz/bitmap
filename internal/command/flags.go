package command

import (
	"fmt"
	"os"
	"strings"
)

// Task описывает одну операцию в цепочке
type Task struct {
	Name  string
	Value string
}

type CommandArgs struct {
	Tasks      []Task
	InputFile  string
	OutputFile string
}

const (
	GeneralHelp = `Usage:
  bitmap <command> [arguments]

The commands are:
  header    prints bitmap file header information
  apply     applies processing to the image and saves it to the file`

	HeaderHelp = `Usage:
  bitmap header <source_file>

Description:
  Prints bitmap file header information`

	ApplyHelp = `Usage:
  bitmap apply [options] <source_file> <output_file>

The options are:
  -h, --help    prints program usage information
  --mirror=     horizontal, vertical
  --rotate=     right, left, 180
  --filter=     negative, blue, red, green
  --crop=       <x>-<y>-<width>-<height>`
)

func ParseArgs(args []string) (*CommandArgs, error) {
	if len(args) == 0 {
		fmt.Println(GeneralHelp)
		os.Exit(0)
	}

	subCommand := args[0]

	if subCommand == "-h" || subCommand == "--help" || subCommand == "--helps" || subCommand == "-help" || subCommand == "--h" || subCommand == "-helps" {
		fmt.Println(GeneralHelp)
		os.Exit(0)
	}

	switch subCommand {
	case "header":
		if len(args) < 2 {
			fmt.Println(HeaderHelp)
			os.Exit(1)
		}
		if containsHelp(args[1]) {
			fmt.Println(HeaderHelp)
			os.Exit(0)
		}
		return nil, nil

	case "apply":
		if len(args) < 2 {
			fmt.Println(ApplyHelp)
			os.Exit(1)
		}
		if containsHelp(args[1]) {
			fmt.Println(ApplyHelp)
			os.Exit(0)
		}
		return handleApply(args[1:])

	default:
		fmt.Printf("Unknown command: %s\n", subCommand)
		fmt.Println(GeneralHelp)
		os.Exit(1)
	}
	return nil, fmt.Errorf("Error")
}

func containsHelp(args string) bool {
	if args == "-h" || args == "--help" || args == "--helps" || args == "-help" || args == "--h" || args == "-helps" {
		return true
	}

	return false
}

func handleHeader(args []string) {
	if len(args) < 1 {
		fmt.Println("Error: source file required")
		fmt.Println(HeaderHelp)
		os.Exit(1)
	}
}

func handleApply(args []string) (*CommandArgs, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("Error: apply requires source and output files")
	}

	cmdArgs := &CommandArgs{}

	cmdArgs.InputFile = args[len(args)-2]
	cmdArgs.OutputFile = args[len(args)-1]
	if !strings.HasSuffix(cmdArgs.OutputFile, "bmp") {
		return nil, fmt.Errorf("Error: the file must be bmp format (example.bmp)")
	}

	for i := 0; i < len(args)-2; i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "--") {
			if strings.Contains(arg, "=") {
				parts := strings.SplitN(strings.TrimPrefix(arg, "--"), "=", 2)
				cmdArgs.Tasks = append(cmdArgs.Tasks, Task{
					Name:  parts[0],
					Value: strings.Trim(parts[1], "\"'"),
				})
			} else {
				return nil, fmt.Errorf("invalid flag format: %s", arg)
			}
		} else if strings.HasPrefix(arg, "-") {
			if strings.Contains(arg, "=") {
				parts := strings.SplitN(strings.TrimPrefix(arg, "-"), "=", 2)
				cmdArgs.Tasks = append(cmdArgs.Tasks, Task{
					Name:  parts[0],
					Value: strings.Trim(parts[1], "\"'"),
				})
			} else {
				return nil, fmt.Errorf("invalid flag format: %s", arg)
			}
		} else {
			return nil, fmt.Errorf("unexpected argument: %s (you forget '--', '-')", arg)
		}
	}

	if cmdArgs.InputFile == "" || cmdArgs.OutputFile == "" {
		return nil, fmt.Errorf("input and output files are required")
	}

	return cmdArgs, nil
}
