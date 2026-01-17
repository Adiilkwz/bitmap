package main

import (
	"bitmap/internal/bmp"
	"bitmap/internal/command"
	"bitmap/internal/filter"
	"fmt"
)

func main() {
	data, err := bmp.ReadBMP("bigsample.bmp")
	if err != nil {
		fmt.Println(err.Error())
	}
	// fmt.Println(fileheader)
	// fmt.Println(dibheader)
	// fmt.Println(pixels)
	// fmt.Println(transform.Mirror(pixels, "v"))
	// fmt.Println(pixels[0])
	// blue := (filter.FilterBlue(pixels))
	// fmt.Println(blue[0])
	// fmt.Println(len(pixels))
	// fmt.Println(pixels)
	data.Pixels = filter.FilterBlue(data.Pixels)
	// fmt.Println(blue)
	command.PrintHeader(data.FileHeader, data.DIBHeader)
	bmp.WriteBMP("bigsampleblue.bmp", data)
}
