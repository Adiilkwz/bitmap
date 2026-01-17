package bmp

import (
	"bitmap/internal/uutils"
	"encoding/binary"
	"os"
)

func WriteBMP(filename string, data *BMPData) error {
	// TODO менять данные в хедере в зависимости от размера матрицы
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := binary.Write(file, binary.LittleEndian, data.FileHeader); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, data.DIBHeader); err != nil {
		return err
	}

	if len(data.ExtraHeaderBytes) > 0 {
		if _, err := file.Write(data.ExtraHeaderBytes); err != nil {
			return err
		}
	}

	respixel := uutils.Slice(data.Pixels)

	if _, err := file.Write(respixel); err != nil {
		return err
	}

	return nil
}
