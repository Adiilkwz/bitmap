package uutils

import (
	"bitmap/internal/image"
)

func Reverse(slice []byte) []byte {
	result := make([]byte, 0, len(slice))

	for i := len(slice) - 1; i >= 0; i-- {
		result = append(result, slice[i])
	}

	return result
}

func RowSplit(data []byte, rowsize int, imageWidth int) [][]image.Pixel {
	var matrixPixels [][]image.Pixel

	for i := 0; i+rowsize <= len(data); i += rowsize {
		pixels := make([]image.Pixel, imageWidth)
		for j := 0; j+2 < rowsize; j += 3 {
			pixels[j/3] = image.NewPixel(data[i+j+2], data[i+j+1], data[i+j])
		}
		matrixPixels = append(matrixPixels, pixels)
	}

	return matrixPixels
}

func Slice(data [][]image.Pixel) []byte {
	if len(data) == 0 {
		return []byte{}
	}

	width := len(data[0])
	height := len(data)

	rowSize := ((width*3 + 3) / 4) * 4
	paddingSize := rowSize - width*3

	result := make([]byte, 0, rowSize*height)
	padding := make([]byte, paddingSize)

	for _, row := range data {
		for _, pixel := range row {
			result = append(result, pixel.B)
			result = append(result, pixel.G)
			result = append(result, pixel.R)
		}
		result = append(result, padding...)
	}

	return result
}

func ReverseRows(pixels [][]image.Pixel) {
	for i, j := 0, len(pixels)-1; i < j; i, j = i+1, j-1 {
		pixels[i], pixels[j] = pixels[j], pixels[i]
	}
}

func ContainsHelp(args string) bool {
	if args == "-h" || args == "--help" || args == "--helps" || args == "-help" || args == "--h" || args == "-helps" {
		return true
	}

	return false
}
