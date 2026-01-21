package image

// import "fmt"

// // Image represents a bitmap image with pixel data
// type Image struct {
// 	Width  int       // Width in pixels
// 	Height int       // Height in pixels
// 	Pixels [][]Pixel // 2D array of pixels [y][x]
// }

// // NewImage creates a new image with given dimensions
// // Pixels are initialized to black (0, 0, 0)
// func NewImage(width, height int) *Image {
// 	if width <= 0 || height <= 0 {
// 		return nil
// 	}

// 	pixels := make([][]Pixel, height)
// 	for y := 0; y < height; y++ {
// 		pixels[y] = make([]Pixel, width)
// 	}

// 	return &Image{
// 		Width:  width,
// 		Height: height,
// 		Pixels: pixels,
// 	}
// }

// // GetPixel returns pixel at given coordinates
// // Returns error if coordinates are out of bounds
// func (img *Image) GetPixel(x, y int) (Pixel, error) {
// 	if !img.InBounds(x, y) {
// 		return Pixel{}, fmt.Errorf("coordinates (%d, %d) out of bounds", x, y)
// 	}
// 	return img.Pixels[y][x], nil
// }

// // SetPixel sets pixel at given coordinates
// // Returns error if coordinates are out of bounds
// func (img *Image) SetPixel(x, y int, pixel Pixel) error {
// 	if !img.InBounds(x, y) {
// 		return fmt.Errorf("coordinates (%d, %d) out of bounds", x, y)
// 	}
// 	img.Pixels[y][x] = pixel
// 	return nil
// }

// // InBounds checks if coordinates are within image bounds
// func (img *Image) InBounds(x, y int) bool {
// 	return x >= 0 && x < img.Width && y >= 0 && y < img.Height
// }
