package filter

func FilterBlue(pixels [][]byte) [][]byte {
	for i := 0; i < len(pixels); i++ {
		for j := 0; j < len(pixels[i]); j++ {
			if j%3 == 0 {
				continue
			} else {
				pixels[i][j] = 0
			}
		}
	}
	return pixels
}
