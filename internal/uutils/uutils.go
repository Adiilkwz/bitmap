package uutils

func Reverse(slice []byte) []byte {
	result := make([]byte, 0, len(slice))

	for i := len(slice) - 1; i >= 0; i-- {
		result = append(result, slice[i])
	}

	return result
}

func RowSplit(data []byte, rowsize int) [][]byte {
	var matrixPixels [][]byte

	for i := 0; i+rowsize <= len(data); i += rowsize {
		matrixPixels = append(matrixPixels, data[i:i+rowsize])
	}

	return matrixPixels
}

func Slice(data [][]byte) []byte {
	var result []byte
	for _, r := range data {
		result = append(result, r...)
	}
	return result
}
