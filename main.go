package main

import (
	"bitmap/internal/bmp"
	"bitmap/internal/transform"
	"fmt"
)

func main() {
	// flags := cli.ParseFlags()
	// if len(os.Args) > 2 {
	// 	cli.Usage()
	// 	return
	// }
	// args := os.Args[1]
	// data, err := parser.ParseArgs(os.Args[2:])
	// if err != nil {
	// 	return
	// }
	// fmt.Println(data)
	// switch args {
	// case "header":
	// 	cli.HeaderInfo("sample.bmp")
	// case "apply":
	// 	// switch data {
	// 	// case mirror
	// 	//  	fmt.Println(" ")
	// 	// default
	// 	// 	fmt.Println(" ")
	// 	fmt.Println("apply")
	// }
	fileheader, dibheader, pixels, _ := bmp.ReadBMP("sample.bmp")
	fmt.Println(fileheader)
	fmt.Println(dibheader)
	// fmt.Println(pixels)
	fmt.Println(transform.Mirror(pixels, "v"))
	// fmt.Println("BMP Header:")
	// fmt.Println(string(fileheader.FileType[0]) + string(fileheader.FileType[1]))
	// fmt.Println(fileheader.FileSizeInBytes)
	// fmt.Println(fileheader.HeaderSize)
	// fmt.Println("DIB Header:")
	// fmt.Println(dibheader.DibHeaderSize)
	// fmt.Println(dibheader.WidthInPixels)
	// fmt.Println(dibheader.HeightInPixels)
	// fmt.Println(dibheader.PixelSizeInBits)
	// fmt.Println(dibheader.ImageSizeInBytes)
	// fmt.Println(pixels)
}
