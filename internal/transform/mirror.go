package transform

import (
	"bitmap/internal/uutils"
	"log"
)

func Mirror(matrix [][]byte, direction string) [][]byte {
	if direction == "horizontal" || direction == "h" || direction == "horizontally" || direction == "hor" {
		for i := 0; i < len(matrix); i++ {
			matrix[i] = uutils.Reverse(matrix[i])
		}

		return matrix
	}

	if direction == "vertical" || direction == "v" || direction == "vertically" || direction == "ver" {
		j := len(matrix) - 1
		for i := 0; i < len(matrix)/2; i++ {
			matrix[i], matrix[j] = matrix[j], matrix[i]
			j--
		}

		return matrix
	}

	log.Fatal("Error: Didn`t provided a direction to rotating")
	return nil
}
