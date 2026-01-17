package bmp

import (
	"bitmap/internal/uutils"
	"encoding/binary"
	"io"
	"os"
)

func ReadBMP(filename string) (*BMPData, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	if err := validate(file); err != nil {
		return nil, err
	}

	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return nil, err
	}

	fileHeader := &BitmapFileHeader{}
	dibHeader := &DIBHeader{}

	if err := binary.Read(file, binary.LittleEndian, fileHeader); err != nil {
		return nil, err
	}

	if err := binary.Read(file, binary.LittleEndian, dibHeader); err != nil {
		return nil, err
	}

	var extraHeaderBytes []byte
	if dibHeader.DibHeaderSize > 40 {
		extraBytes := int(dibHeader.DibHeaderSize - 40)
		extraHeaderBytes = make([]byte, extraBytes)
		if _, err := file.Read(extraHeaderBytes); err != nil {
			return nil, err
		}
	}

	RowSize := int((int(dibHeader.PixelSizeInBits)*int(dibHeader.WidthInPixels)+31)/32) * 4
	TotalSize := RowSize * int(dibHeader.HeightInPixels)
	bytes := make([]byte, TotalSize)
	if _, err := file.Read(bytes); err != nil {
		return nil, err
	}

	matrixpixel := uutils.RowSplit(bytes, RowSize, int(dibHeader.WidthInPixels))

	return &BMPData{
		FileHeader:       fileHeader,
		DIBHeader:        dibHeader,
		ExtraHeaderBytes: extraHeaderBytes,
		Pixels:           matrixpixel,
	}, nil
}
