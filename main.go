package main

import (
	"bitmap/internal/bmp"
	"bitmap/internal/filter"
	"fmt"
)

func main() {
	fileHeader, DIBHeader, pixels, err := bmp.ReadBMP("bigsample.bmp")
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
	// blue := filter.FilterBlue(pixels)
	// green := filter.FilterGreen(pixels)
	mirror := filter.FilterBlur(pixels, 50)
	// fmt.Println(blue)
	// bmp.WriteBMP("sampleblue.bmp", fileHeader, DIBHeader, blue)
	// bmp.WriteBMP("samplegreen.bmp", fileHeader, DIBHeader, green)
	bmp.WriteBMP("samplered.bmp", fileHeader, DIBHeader, mirror)
}
