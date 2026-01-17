package main

import (
	"bitmap/internal/bmp"
	"bitmap/internal/filter"
)

func main() {
	fileheader, dibheader, pixels, _ := bmp.ReadBMP("sample.bmp")
	// fmt.Println(fileheader)
	// fmt.Println(dibheader)
	// fmt.Println(pixels)
	// fmt.Println(transform.Mirror(pixels, "v"))
	// fmt.Println(pixels[0])
	// blue := (filter.FilterBlue(pixels))
	// fmt.Println(blue[0])
	// fmt.Println(len(pixels))
	blue := filter.FilterBlue(pixels)
	bmp.WriteBMP("sample1_blue_", fileheader, dibheader, blue)
}
