package transform

import (
	"bitmap/internal/image"
	"strconv"
)

func RotateMatrix(matrix [][]image.Pixel, direction string) [][]image.Pixel {
	// values := []string{"90", "180", "270", "left", "-90", "-180", "-270"}
	degree := 0

	switch direction {
	case "right":
		{
			degree = 90
		}
	case "left":
		{
			degree = 270
		}
	default:
		{
			degree, _ = strconv.Atoi(direction)
		}
	}

	if degree < 0 {
		degree = 360
	}
	times := (degree / 90) % 4
	if times == 0 {
		return matrix
	}
	if times == 1 {
		matrix = Mirror(Rotate(matrix), "h")
	}
	if times == 2 {
		matrix = Mirror(matrix, "v")
	}
	if times == 3 {
		matrix = Mirror(Rotate(Mirror(matrix, "v")), "h")
	}

	return matrix
}

func Rotate(matrix [][]image.Pixel) [][]image.Pixel {
	column := len(matrix)
	row := len(matrix[0])
	newMatrix := make([][]image.Pixel, column)
	for i := 0; i < len(newMatrix); i++ {
		newMatrix[i] = make([]image.Pixel, row)
	}

	for i := 0; i < row; i++ {
		if i == len(matrix) {
			break
		}
		for j := 0; j < column; j++ {
			newMatrix[j][row-i-1] = matrix[i][j]
		}
	}

	return newMatrix
}
