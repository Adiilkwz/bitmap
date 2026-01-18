package filter

import (
	"bitmap/internal/image"
)

func FilterBlue(pixels [][]image.Pixel) [][]image.Pixel {
	for i := 0; i < len(pixels); i++ {
		for j := 0; j < len(pixels[i]); j++ {
			pixels[i][j].G = 0
			pixels[i][j].R = 0
		}
	}
	return pixels
}

func FilterGreen(pixels [][]image.Pixel) [][]image.Pixel {
	for i := 0; i < len(pixels); i++ {
		for j := 0; j < len(pixels[i]); j++ {
			pixels[i][j].B = 0
			pixels[i][j].R = 0
		}
	}
	return pixels
}

func FilterRed(pixels [][]image.Pixel) [][]image.Pixel {
	for i := 0; i < len(pixels); i++ {
		for j := 0; j < len(pixels[i]); j++ {
			pixels[i][j].G = 0
			pixels[i][j].B = 0
		}
	}
	return pixels
}
