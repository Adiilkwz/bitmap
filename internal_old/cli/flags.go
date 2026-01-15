package cli

import (
	"bitmap/internal_old/config"
	"flag"
	"fmt"
)

func ParseFlags() *config.Flag {
	cfg := &config.Flag{}
	flag.BoolVar(&cfg.MirrorFlag, "mirror", true, "Mirrors a bitmap image either horizontally or vertically.")
	flag.BoolVar(&cfg.FilterFlag, "filter", false, "Filters to images.")
	flag.BoolVar(&cfg.RotateFlag, "rotate", false, "Rotates a bitmap image by a specified angle.")
	flag.BoolVar(&cfg.CropFlag, "crop", false, "trims a bitmap image according to specified parameters.")

	flag.Usage = Usage

	flag.Parse()

	return cfg
}

func Usage() {
	fmt.Println("	bitmap <command> [arguments]")
	fmt.Println("")
	fmt.Println("The commands are:")
	fmt.Println("  	header    prints bitmap file header information")
	fmt.Println("	apply     applies processing to the image and saves it to the file")
}
