package uutils

func Reverse(slice []byte) []byte {
	result := make([]byte, 0, len(slice))

	for i := len(slice) - 1; i >= 0; i-- {
		result = append(result, slice[i])
	}

	return result
}

// // A helper to make sure values stay between 0-255
// func Cramp(value float64) byte {
// 	if value < 0 {
// 		return 0
// 	}

// 	if value > 255 {
// 		return 255
// 	}

// 	return byte(value)
// }
