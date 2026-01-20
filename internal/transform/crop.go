package transform

import (
	"bitmap/internal/image"
	"log"
	"strconv"
	"strings"
)

func Crop(matrix [][]image.Pixel, params string) [][]image.Pixel {
	if len(params) == 0 {
		log.Fatal("Error: not provided params for crop")
	}

	values := strings.Split(params, "-")

	offsetX, _ := strconv.Atoi(values[0])
	offsetY, _ := strconv.Atoi(values[1])

	if offsetX < 0 || offsetY < 0 {
		log.Fatal("Error: offsetX or offsetY cant be negative")
	}

	var resultHeight int
	var resultWidth int

	if len(values) == 4 {
		width, _ := strconv.Atoi(values[2])
		height, _ := strconv.Atoi(values[3])

		resultWidth = width
		resultHeight = height
		if resultHeight+offsetY > len(matrix[0]) || resultWidth+offsetX > len(matrix) {
			log.Fatal("Error ")
		}
	}

	if len(values) == 2 {
		resultHeight = len(matrix) - offsetY
		resultWidth = len(matrix[0]) - offsetX
	}

	result := make([][]image.Pixel, resultHeight)

	for i := 0; i < resultHeight; i++ {
		result[i] = matrix[offsetY+i][offsetX : offsetX+resultWidth]
	}

	return result
}
