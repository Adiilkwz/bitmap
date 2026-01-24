package transform

import (
	"bitmap/internal"
	"bitmap/internal/image"
)

func Mirror(matrix [][]image.Pixel, direction string) ([][]image.Pixel, error) {
	if direction == "horizontal" || direction == "h" || direction == "horizontally" || direction == "hor" {
		for i := 0; i < len(matrix); i++ {
			width := len(matrix[i])
			for j := 0; j < width/2; j++ {
				matrix[i][j], matrix[i][width-1-j] = matrix[i][width-1-j], matrix[i][j]
			}

		}

		return matrix, nil
	}

	if direction == "vertical" || direction == "v" || direction == "vertically" || direction == "ver" {
		j := len(matrix) - 1
		for i := 0; i < len(matrix)/2; i++ {
			matrix[i], matrix[j] = matrix[j], matrix[i]
			j--
		}

		return matrix, nil
	}

	return nil, internal.ErrNoRotatingDirecton
}
