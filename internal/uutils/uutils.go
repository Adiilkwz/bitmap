package uutils

func Reverse(slice []byte) []byte {
	result := make([]byte, 0, len(slice))

	for i := len(slice) - 1; i >= 0; i-- {
		result = append(result, slice[i])
	}

	return result
}
