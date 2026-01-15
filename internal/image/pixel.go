package image

// Pixel represents a single pixel with RGB color values
// BMP stores colors in BGR format, but we work with RGB internally
type Pixel struct {
	R uint8 // Red component (0-255)
	G uint8 // Green component (0-255)
	B uint8 // Blue component (0-255)
}

// NewPixel creates a new pixel with given RGB values
func NewPixel(r, g, b uint8) Pixel {
	return Pixel{R: r, G: g, B: b}
}

// FromBGR creates a pixel from BGR byte array (as stored in BMP)
func FromBGR(bgr [3]byte) Pixel {
	return Pixel{
		R: bgr[2], // Red is third byte
		G: bgr[1], // Green is second byte
		B: bgr[0], // Blue is first byte
	}
}

// Equals checks if two pixels are equal
func (p Pixel) Equals(other Pixel) bool {
	return p.R == other.R && p.G == other.G && p.B == other.B
}

// Clone creates a copy of the pixel
func (p Pixel) Clone() Pixel {
	return Pixel{R: p.R, G: p.G, B: p.B}
}
