package bmp

import (
	"encoding/binary"
	"io"
	"os"

	"bitmap/internal/image"
	"bitmap/internal/uutils"
)

func ReadBMP(filename string) (*BitmapFileHeader, *DIBHeader, [][]image.Pixel, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, nil, nil, err
	}
	defer file.Close()

	if err := validate(file); err != nil {
		return nil, nil, nil, err
	}

	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return nil, nil, nil, err
	}

	fileHeader := &BitmapFileHeader{}
	dibHeader := &DIBHeader{}

	if err := binary.Read(file, binary.LittleEndian, fileHeader); err != nil {
		return nil, nil, nil, err
	}

	if err := binary.Read(file, binary.LittleEndian, dibHeader); err != nil {
		return nil, nil, nil, err
	}

	if dibHeader.DibHeaderSize > 40 {
		extraBytes := int64(dibHeader.DibHeaderSize - 40)
		if _, err := file.Seek(extraBytes, io.SeekCurrent); err != nil {
			return nil, nil, nil, err
		}
	}

	RowSize := int((int(dibHeader.PixelSizeInBits)*int(dibHeader.WidthInPixels)+31)/32) * 4
	TotalSize := RowSize * int(dibHeader.HeightInPixels)
	bytes := make([]byte, TotalSize)
	if _, err := file.Read(bytes); err != nil {
		return nil, nil, nil, err
	}

	matrixpixel := uutils.RowSplit(bytes, RowSize, int(dibHeader.WidthInPixels))
	uutils.ReverseRows(matrixpixel)

	return fileHeader, dibHeader, matrixpixel, nil
}
