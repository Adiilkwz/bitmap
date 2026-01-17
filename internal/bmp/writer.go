package bmp

import (
	"bitmap/internal/uutils"
	"encoding/binary"
	"os"
)

func WriteBMP(filename string, bh *BitmapFileHeader, dh *DIBHeader, pixels [][]byte) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := binary.Write(file, binary.LittleEndian, bh); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, dh); err != nil {
		return err
	}

	respixel := uutils.Slice(pixels)

	if _, err := file.Write(respixel); err != nil {
		panic(err)
	}

	return nil
}
