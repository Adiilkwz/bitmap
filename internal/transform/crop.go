package transform

import (
	"fmt"
	"strconv"
	"strings"

	"bitmap/internal"
	"bitmap/internal/image"
)

func Crop(matrix [][]image.Pixel, params string) ([][]image.Pixel, error) {
	if len(params) == 0 {
		return nil, internal.ErrNoParamsCrop
	}

	values := strings.Split(params, "-")
	if !(len(values) == 2 || len(values) == 4) {
		return nil, internal.ErrTooManyParams
	}

	offsetX, errX := strconv.Atoi(values[0])
	offsetY, errY := strconv.Atoi(values[1])

	if errX != nil {
		return nil, errX
	}

	if errY != nil {
		return nil, errY
	}

	if offsetX < 0 || offsetY < 0 {
		return nil, internal.ErrNegativeOffset
	}

	var resultHeight int
	var resultWidth int

	if len(values) == 4 {
		width, errX := strconv.Atoi(values[2])
		height, errY := strconv.Atoi(values[3])

		if errX != nil {
			return nil, errX
		}

		if errY != nil {
			return nil, errY
		}
		if width == 0 || height == 0 {
			return nil, fmt.Errorf("Width and Height can't be 0")
		}

		resultWidth = width
		resultHeight = height
		fmt.Print(len(matrix))
		fmt.Print(len(matrix[0]))
		if resultHeight+offsetY > len(matrix) || resultWidth+offsetX > len(matrix[0]) {
			return nil, internal.ErrCropOutOfImage
		}
	}

	if len(values) == 2 {
		resultHeight = len(matrix) - offsetY
		resultWidth = len(matrix[0]) - offsetX

		if offsetX >= len(matrix[0]) || offsetY >= len(matrix) {
			return nil, fmt.Errorf("offsetX and offsetY can't equal or more than  width and height")
		}

		if resultHeight < 0 || resultWidth < 0 {
			return nil, internal.ErrNegativeSize
		}
	}

	result := make([][]image.Pixel, resultHeight)

	for i := 0; i < resultHeight; i++ {
		result[i] = matrix[offsetY+i][offsetX : offsetX+resultWidth]
	}

	return result, nil
}
