package filter

const (
	BlueOffset  = 0
	GreenOffset = 1
	RedOffset   = 2
	Step        = 3
)

func FilterBlue(matrix [][]byte) {
	for y := 0; y < len(matrix); y++ {
		row := matrix[y]

		for x := 0; x < len(row); x += Step {
			row[x+GreenOffset] = 0
			row[x+RedOffset] = 0
		}
	}
}

func FilterGreen(matrix [][]byte) {
	for y := 0; y < len(matrix); y++ {
		row := matrix[y]

		for x := 0; x < len(row); x += Step {
			row[x+BlueOffset] = 0
			row[x+RedOffset] = 0
		}
	}
}

func FilterRed(matrix [][]byte) {
	for y := 0; y < len(matrix); y++ {
		row := matrix[y]

		for x := 0; x < len(row); x += Step {
			row[x+BlueOffset] = 0
			row[x+GreenOffset] = 0
		}
	}
}
