package image

type Pixel struct {
	R byte
	G byte
	B byte
}

func NewPixel(r, g, b uint8) Pixel {
	return Pixel{R: r, G: g, B: b}
}
