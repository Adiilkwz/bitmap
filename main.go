package main

import (
	"fmt"
	"log"
	"os"

	"bitmap/internal/bmp"
	"bitmap/internal/command"
)

func main() {
	args := os.Args[1:]

	cmdArgs, err := command.ParseArgs(args)
	if err != nil {
		log.Fatal(err)
	}

	subCommand := args[0]

	if subCommand == "header" {
		fileName := args[1]
		fileHeader, dibHeader, _, err := bmp.ReadBMP(fileName)
		if err != nil {
			log.Fatalf("Error reading file: %v", err)
		}
		command.PrintHeaders(fileHeader, dibHeader)
		return
	}

	if subCommand == "apply" {
		bh, dh, pixels, err := bmp.ReadBMP(cmdArgs.InputFile)
		if err != nil {
			log.Fatal(err)
		}

		for _, task := range cmdArgs.Tasks {
			pixels, err = command.ApplyOperation(task.Name, pixels, task.Value)
			if err != nil {
				fmt.Printf("Error applying operation '%s': %v\n", task.Name, err)
				os.Exit(1)
			}
		}

		err = bmp.WriteBMP(cmdArgs.OutputFile, bh, dh, pixels)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Processing complete.")
	}
}
