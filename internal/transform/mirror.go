package transform

import (
	"bitmap/internal/uutils"
	"log"
)

func Mirror(direction string) {
	matrix := [][]int{
		{1, 1, 1, 1, 1},
		{1, 1, 1, 1, 1},
		{2, 2, 2, 2, 2},
		{0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0},
	}

	if direction == "horizontal" || direction == "h" || direction == "horizontally" || direction == "hor" {
		for i := 0; i < len(matrix); i++ {
			matrix[i] = uutils.Reverse(matrix[i])
		}
	}

	if direction == "vertical" || direction == "v" || direction == "vertically" || direction == "ver" {
		j := len(matrix) - 1
		for i := 0; i < len(matrix)/2; i++ {
			matrix[i], matrix[j] = matrix[j], matrix[i]
			j--
		}
	}

	log.Fatal("Didn`t provided direction")

}
