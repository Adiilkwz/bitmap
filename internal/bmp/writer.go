package bmp

import (
	"encoding/binary"
	"fmt"
	"os"
)

func ReadBMP(filename string) (*BitmapFileHeader, *DIBHeader, [][]byte, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, nil, nil, err
	}
	defer file.Close()

	fileHeader := &BitmapFileHeader{}
	dibHeader := &DIBHeader{}

	if err := binary.Read(file, binary.LittleEndian, fileHeader); err != nil {
		return nil, nil, nil, err
	}

	if string(fileHeader.FileType[:]) != "BM" {
		return nil, nil, nil, fmt.Errorf("Error: not a BMP file")
	}

	if err := binary.Read(file, binary.LittleEndian, dibHeader); err != nil {
		return nil, nil, nil, err
	}

	RowSize := int((dibHeader.PixelSizeInBits*uint16(dibHeader.WidthInPixels)+31)/32) * 4
	fmt.Println(RowSize)
	TotalSize := RowSize * int(dibHeader.HeightInPixels)
	pixels := make([]byte, TotalSize)
	if _, err := file.ReadAt(pixels, int64(fileHeader.HeaderSize)); err != nil {
		return nil, nil, nil, err
	}

	matrixpixel := RowSplit(pixels, RowSize)

	return fileHeader, dibHeader, matrixpixel, nil
}

func RowSplit(data []byte, rowsize int) [][]byte {
	var matrixPixels [][]byte

	for i := 0; i+rowsize <= len(data); i += rowsize {
		matrixPixels = append(matrixPixels, data[i:i+rowsize])
	}

	return matrixPixels
}
