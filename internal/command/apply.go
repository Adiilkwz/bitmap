package command

import (
	"fmt"

	"bitmap/internal"
	"bitmap/internal/filter"
	"bitmap/internal/image"
	"bitmap/internal/transform"
)

func ApplyOperation(op string, pixels [][]image.Pixel, params string) ([][]image.Pixel, error) {
	var result [][]image.Pixel
	var err error

	switch op {
	case "mirror":
		result, err = transform.Mirror(pixels, params)
	case "rotate":
		result, err = transform.RotateMatrix(pixels, params)
	case "crop":
		result, err = transform.Crop(pixels, params)
	case "filter":
		result, err = applyFilter(pixels, params)
	default:
		return nil, fmt.Errorf("%w: %s", internal.ErrUknownOperator, op)
	}

	return result, err
}

func applyFilter(pixels [][]image.Pixel, name string) ([][]image.Pixel, error) {
	switch name {
	case "blue":
		return filter.FilterBlue(pixels), nil
	case "green":
		return filter.FilterGreen(pixels), nil
	case "red":
		return filter.FilterRed(pixels), nil
	case "grayscale":
		return filter.FilterGrayscale(pixels), nil
	case "negative":
		return filter.FilterNegative(pixels), nil
	case "pixelate":
		return filter.FilterPixelate(pixels), nil
	case "blur":
		return filter.FilterBlur(pixels), nil
	default:
		return nil, fmt.Errorf("%w: %s", internal.ErrInvalidFilterValue, name)
	}
}
