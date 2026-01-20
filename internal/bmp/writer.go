package bmp

import (
	"bitmap/internal/image"
	"bitmap/internal/uutils"
	"encoding/binary"
	"os"
)

func WriteBMP(filename string, fileHeader *BitmapFileHeader, DIBHeader *DIBHeader, pixels [][]image.Pixel) error {
	// TODO менять данные в хедере в зависимости от размера матрицы
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	DIBHeader.UpdateHeader(fileHeader, pixels)
	if err := binary.Write(file, binary.LittleEndian, fileHeader); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, DIBHeader); err != nil {
		return err
	}
	if DIBHeader.DibHeaderSize > 40 {
		extraBytes := make([]byte, DIBHeader.DibHeaderSize-40)
		if _, err := file.Write(extraBytes); err != nil {
			return err
		}
	}

	uutils.ReverseRows(pixels)
	respixel := uutils.Slice(pixels)

	if _, err := file.Write(respixel); err != nil {
		return err
	}

	return nil
}
