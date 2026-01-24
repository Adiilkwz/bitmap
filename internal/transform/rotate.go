package transform

import (
	"fmt"
	"strconv"

	"bitmap/internal"
	"bitmap/internal/image"
)

func RotateMatrix(matrix [][]image.Pixel, angle string) ([][]image.Pixel, error) {
	if len(matrix) == 0 {
		return matrix, nil
	}

	if angle == "left" {
		return rotate90(rotate90(rotate90(matrix))), nil
	} else if angle == "right" {
		return rotate90(matrix), nil
	}

	number, err := strconv.Atoi(angle)
	if err != nil {
		return nil, fmt.Errorf("%w\n%w", err, internal.ErrInvalidAngle)
	}
	degree := (number + 360) % 360

	switch degree {

	case 90:
		return rotate90(matrix), nil
	case 180:
		return rotate90(rotate90(matrix)), nil
	case 270:
		return rotate90(rotate90(rotate90(matrix))), nil
	case 0:
		return matrix, nil
	default:
		return nil, internal.ErrUnsoportedAngle
	}
}

func rotate90(matrix [][]image.Pixel) [][]image.Pixel {
	row := len(matrix)
	column := len(matrix[0])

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
