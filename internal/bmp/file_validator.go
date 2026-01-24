package bmp

import (
	"encoding/binary"
	"io"
	"math"
	"os"
	"strings"

	"bitmap/internal"
)

func validate(file *os.File) error {
	fileContent, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	err = validateSignature(fileContent)
	if err != nil {
		return err
	}

	err = validateFileSize(fileContent)
	if err != nil {
		return err
	}

	err = validateBitsPerPixel(fileContent)
	if err != nil {
		return err
	}

	err = ValidateCompression(fileContent)
	if err != nil {
		return err
	}

	err = ValidateImageSize(fileContent)
	if err != nil {
		return err
	}

	err = ValidatePixelDataOffset(fileContent)
	if err != nil {
		return err
	}

	return nil
}

func validateFileSize(data []byte) error {
	if len(data) < 54 {
		return internal.ErrFileTooShort
	}

	declaredSize := binary.LittleEndian.Uint32(data[2:6])
	if int(declaredSize) != len(data) {
		return internal.ErrDeclaredSizeMismatch
	}

	return nil
}

func validateSignature(data []byte) error {
	if string(data[0:2]) != "BM" {
		return internal.ErrInvalidSignature
	}

	return nil
}

func validateBitsPerPixel(data []byte) error {
	bitsPerPixel := binary.LittleEndian.Uint16(data[28:30])

	if bitsPerPixel != 24 {
		return internal.ErrBitsPerPixel
	}

	return nil
}

func ValidateCompression(data []byte) error {
	compression := binary.LittleEndian.Uint32(data[30:34])

	if compression != 0 {
		return internal.ErrCompressedFile
	}

	return nil
}

func ValidateImageSize(data []byte) error {
	width := int32(binary.LittleEndian.Uint32(data[18:22]))
	height := int32(binary.LittleEndian.Uint32(data[22:26]))

	if width <= 0 {
		return internal.ErrInvalidWidth
	}

	if height == 0 {
		return internal.ErrInvalidHeight
	}

	if math.Abs(float64(height)) > 30000 || width > 30000 {
		return internal.ErrFileTooLarge
	}

	return nil
}

func ValidatePixelDataOffset(data []byte) error {
	offset := binary.LittleEndian.Uint32(data[10:14])

	if offset < 54 || int(offset) >= len(data) {
		return internal.ErrInvalidOffset
	}

	return nil
}

func ChechBmpFile(input, output string) bool {
	if !strings.HasSuffix(input, "bmp") || !strings.HasSuffix(output, "bmp") {
		return true
	}
	return false
}
