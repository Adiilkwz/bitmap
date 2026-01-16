package uutils

func Reverse(slice []int) []int {
	result := make([]int, 0, len(slice))

	for i := len(slice) - 1; i >= 0; i-- {
		result = append(result, slice[i])
	}

	return result
}
