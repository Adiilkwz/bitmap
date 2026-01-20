package command

import (
	"bitmap/internal/filter"
	"bitmap/internal/image"
	"bitmap/internal/transform"
	"fmt"
)

func ApplyOperation(op string, pixels [][]image.Pixel, params string) ([][]image.Pixel, error) {
	switch op {
	case "mirror":
		return transform.Mirror(pixels, params), nil
	case "rotate":
		angle := params
		if params == "right" {
			angle = "90"
		} else if params == "left" {
			angle = "270"
		}
		return transform.RotateMatrix(pixels, angle), nil
	case "crop":
		return transform.Crop(pixels, params), nil
	case "filter":
		return applyFilter(pixels, params)
	default:
		return nil, fmt.Errorf("unknown operation: %s", op)
	}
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
		return filter.FilterBlur(pixels, 30), nil
	default:
		return nil, fmt.Errorf("invalid filter value: %s", name)
	}
}
