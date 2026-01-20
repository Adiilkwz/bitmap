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

func FilterPixelate(pixels [][]image.Pixel, blockSize ...int) [][]image.Pixel {
	finalSize := 20

	if len(blockSize) > 0 {
		finalSize = blockSize[0]
	}

	if finalSize <= 0 {
		finalSize = 1
	}

	height := len(pixels)
	width := len(pixels[0])

	for i := 0; i < height; i += finalSize {
		for j := 0; j < width; j += finalSize {
			anchorColor := pixels[i][j]

			for by := 0; by < finalSize; by++ {
				for bx := 0; bx < finalSize; bx++ {
					targetY := i + by
					targetX := j + bx

					if targetY < height && targetX < width {
						pixels[targetY][targetX] = anchorColor
					}
				}
			}
		}
	}

	return pixels
}

// func FilterBlur(pixels [][]image.Pixel) [][]image.Pixel {
// 	height := len(pixels)
// 	width := len(pixels[0])

// 	original := make([][]image.Pixel, height)

// 	for i := range pixels {
// 		original[i] = make([]image.Pixel, len(pixels[i]))
// 		copy(original[i], pixels[i])
// 	}

// 	for y := 0; y < height; y++ {
// 		for x := 0; x < width; x++ {
// 			var rSum, gSum, bSum, count int

// 			for dy := -1; dy <= 1; dy++ {
// 				for dx := -1; dx <= 1; dx++ {
// 					ny, nx := y+dy, x+dx

// 					if ny >= 0 && ny < height && nx >= 0 && nx < width {
// 						rSum += int(original[ny][nx].R)
// 						gSum += int(original[ny][nx].G)
// 						bSum += int(original[ny][nx].B)
// 						count++
// 					}
// 				}
// 			}
// 			pixels[y][x].R = uint8(rSum / count)
// 			pixels[y][x].G = uint8(gSum / count)
// 			pixels[y][x].B = uint8(bSum / count)
// 		}
// 	}
// 	return pixels
// }
