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

func FilterBlur(pixels [][]image.Pixel, radius int) [][]image.Pixel {
	temp := horizontalBlur(pixels, radius)
	return verticalBlur(temp, radius)
}

func horizontalBlur(pixels [][]image.Pixel, radius int) [][]image.Pixel {
	height := len(pixels)
	width := len(pixels[0])
	result := make([][]image.Pixel, height)

	for i := 0; i < height; i++ {
		result[i] = make([]image.Pixel, width)

		var sumR, sumG, sumB int
		var count int

		for k := -radius; k <= radius; k++ {
			if k >= 0 && k < width {
				sumR += int(pixels[i][k].R)
				sumG += int(pixels[i][k].G)
				sumB += int(pixels[i][k].B)
				count++
			}
		}
		result[i][0] = image.NewPixel(uint8(sumR/count), uint8(sumG/count), uint8(sumB/count))

		for j := 1; j < width; j++ {
			leftIdx := j - radius - 1
			if leftIdx >= 0 {
				sumR -= int(pixels[i][leftIdx].R)
				sumG -= int(pixels[i][leftIdx].G)
				sumB -= int(pixels[i][leftIdx].B)
				count--
			}

			rightIdx := j + radius
			if rightIdx < width {
				sumR += int(pixels[i][rightIdx].R)
				sumG += int(pixels[i][rightIdx].G)
				sumB += int(pixels[i][rightIdx].B)
				count++
			}

			result[i][j] = image.NewPixel(uint8(sumR/count), uint8(sumG/count), uint8(sumB/count))
		}
	}

	return result
}

func verticalBlur(pixels [][]image.Pixel, radius int) [][]image.Pixel {
	height := len(pixels)
	width := len(pixels[0])
	result := make([][]image.Pixel, height)

	for i := 0; i < height; i++ {
		result[i] = make([]image.Pixel, width)
	}

	for j := 0; j < width; j++ {
		var sumR, sumG, sumB int
		var count int

		// Инициализация для первого пикселя
		for k := -radius; k <= radius; k++ {
			if k >= 0 && k < height {
				sumR += int(pixels[k][j].R)
				sumG += int(pixels[k][j].G)
				sumB += int(pixels[k][j].B)
				count++
			}
		}
		result[0][j] = image.NewPixel(uint8(sumR/count), uint8(sumG/count), uint8(sumB/count))

		// Скользящее окно для остальных пикселей
		for i := 1; i < height; i++ {
			// Убираем верхний пиксель
			topIdx := i - radius - 1
			if topIdx >= 0 {
				sumR -= int(pixels[topIdx][j].R)
				sumG -= int(pixels[topIdx][j].G)
				sumB -= int(pixels[topIdx][j].B)
				count--
			}

			// Добавляем нижний пиксель
			bottomIdx := i + radius
			if bottomIdx < height {
				sumR += int(pixels[bottomIdx][j].R)
				sumG += int(pixels[bottomIdx][j].G)
				sumB += int(pixels[bottomIdx][j].B)
				count++
			}

			result[i][j] = image.NewPixel(uint8(sumR/count), uint8(sumG/count), uint8(sumB/count))
		}
	}

	return result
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
