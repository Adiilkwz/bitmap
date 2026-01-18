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

func FilterGrayscale(pixels [][]image.Pixel) [][]image.Pixel {
	for i := 0; i < len(pixels); i++ {
		for j := 0; j < len(pixels[i]); j++ {
			r := float64(pixels[i][j].R)
			g := float64(pixels[i][j].G)
			b := float64(pixels[i][j].B)

			gray := 0.299*r + 0.587*g + 0.114*b
			grayByte := uint8(gray)

			pixels[i][j].R = grayByte
			pixels[i][j].G = grayByte
			pixels[i][j].B = grayByte
		}
	}

	return pixels
}

func FilterNegative(pixels [][]image.Pixel) [][]image.Pixel {
	for i := 0; i < len(pixels); i++ {
		for j := 0; j < len(pixels[i]); j++ {
			pixels[i][j].R = 255 - pixels[i][j].R
			pixels[i][j].G = 255 - pixels[i][j].G
			pixels[i][j].B = 255 - pixels[i][j].B
		}
	}

	return pixels
}
