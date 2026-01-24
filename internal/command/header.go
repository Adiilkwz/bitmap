package command

import (
	"fmt"

	"bitmap/internal/bmp"
)

func PrintHeaders(fileHeader *bmp.BitmapFileHeader, dibHeader *bmp.DIBHeader) {
	fmt.Println("=== Bitmap File Header ===")
	fmt.Printf("File Type: %s\n", string(fileHeader.FileType[:]))
	fmt.Printf("File Size: %d bytes\n", fileHeader.FileSizeInBytes)
	fmt.Printf("Reserved1: %d\n", fileHeader.Reserved1)
	fmt.Printf("Reserved2: %d\n", fileHeader.Reserved2)
	fmt.Printf("Data Offset: %d bytes\n", fileHeader.HeaderSize)

	fmt.Println("\n=== DIB Header ===")
	fmt.Printf("DIB Header Size: %d bytes\n", dibHeader.DibHeaderSize)
	fmt.Printf("Width: %d pixels\n", dibHeader.WidthInPixels)
	fmt.Printf("Height: %d pixels\n", dibHeader.HeightInPixels)
	fmt.Printf("Color Planes: %d\n", dibHeader.ColorPlanes)
	fmt.Printf("Bits Per Pixel: %d\n", dibHeader.PixelSizeInBits)
	fmt.Printf("Compression: %d\n", dibHeader.Compression)
	fmt.Printf("Image Size: %d bytes\n", dibHeader.ImageSizeInBytes)
	fmt.Printf("X Pixels Per Meter: %d\n", dibHeader.XPixelsPerMeter)
	fmt.Printf("Y Pixels Per Meter: %d\n", dibHeader.YPixelsPerMeter)
	fmt.Printf("Colors Used: %d\n", dibHeader.ColorsUsed)
	fmt.Printf("Important Colors: %d\n", dibHeader.ImportantColors)
	fmt.Println()
}
