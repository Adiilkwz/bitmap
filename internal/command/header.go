package command

import (
	"bitmap/internal/bmp"
	"fmt"
)

func PrintHeader(bh *bmp.BitmapFileHeader, dh *bmp.DIBHeader) {
	fmt.Println("BMP Header:")
	fmt.Printf("- FileType %s\n", string(bh.FileType[0])+string(bh.FileType[1]))
	fmt.Printf("- FileSizeInBytes %d\n", bh.FileSizeInBytes)
	fmt.Printf("- FileSizeInBytes %d\n", bh.HeaderSize)
	fmt.Println("DIB Header:")
	fmt.Printf("- DibHeaderSize %d\n", dh.DibHeaderSize)
	fmt.Printf("- WidthInPixels %d\n", dh.WidthInPixels)
	fmt.Printf("- HeightInPixels %d\n", dh.HeightInPixels)
	fmt.Printf("- PixelSizeInBits %d\n", dh.PixelSizeInBits)
	fmt.Printf("- ImageSizeInBytes %d\n", dh.ImageSizeInBytes)
}
