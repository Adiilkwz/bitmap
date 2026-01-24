package command

import (
	"fmt"

	"bitmap/internal/bmp"
)

func PrintHeaders(fileHeader *bmp.BitmapFileHeader, dibHeader *bmp.DIBHeader) {
	fmt.Println("=== Bitmap File Header ===")
	fmt.Printf("File Type: %s\n", string(fileHeader.FileType[:]))
	fmt.Printf("FileSizeInBytes: %d bytes\n", fileHeader.FileSizeInBytes)
	fmt.Printf("HeaderSize: %d bytes\n", fileHeader.HeaderSize)

	fmt.Println("\n=== DIB Header ===")
	fmt.Printf("DibHeaderSize: %d bytes\n", dibHeader.DibHeaderSize)
	fmt.Printf("WidthInPixels: %d pixels\n", dibHeader.WidthInPixels)
	fmt.Printf("HeightInPixels: %d pixels\n", dibHeader.HeightInPixels)
	fmt.Printf("PixelSizeInBits: %d\n", dibHeader.PixelSizeInBits)
	fmt.Printf("ImageSizeInBytes: %d bytes\n", dibHeader.ImageSizeInBytes)
	fmt.Println()
}
