package transform

import (
	"bitmap/internal/image"
	"log"
	"strconv"
)

func RotateMatrix(matrix [][]image.Pixel, angle string) [][]image.Pixel {
	if len(matrix) == 0 {
		return matrix
	}

	if angle == "left" {
		return rotate90(rotate90(rotate90(matrix)))
	} else if angle == "right" {
		return rotate90(matrix)
	}

	number, err := strconv.Atoi(angle)
	if err != nil {
		log.Fatal("right (clockwise), 90, 180, 270, left, -90, -180, -270.")
	}
	degree := (number + 360) % 360

	switch degree {

	case 90:
		return rotate90(matrix)
	case 180:
		return rotate90(rotate90(matrix))
	case 270:
		return rotate90(rotate90(rotate90(matrix)))
	case 0:
		return matrix
	default:
		log.Printf("Warning: angle %s not supported, returning original", angle)
		return matrix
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
