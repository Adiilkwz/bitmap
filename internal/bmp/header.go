package bmp

import "bitmap/internal/image"

type BitmapFileHeader struct {
	FileType        [2]byte // "BM"
	FileSizeInBytes uint32
	Reserved1       uint16
	Reserved2       uint16
	HeaderSize      uint32
}

type DIBHeader struct {
	DibHeaderSize    uint32
	WidthInPixels    int32
	HeightInPixels   int32
	ColorPlanes      uint16
	PixelSizeInBits  uint16
	Compression      uint32
	ImageSizeInBytes uint32
	XPixelsPerMeter  int32
	YPixelsPerMeter  int32
	ColorsUsed       uint32
	ImportantColors  uint32
}

func (dh *DIBHeader) UpdateHeader(bh *BitmapFileHeader, matrix [][]image.Pixel) {
	height := len(matrix)
	if height == 0 {
		return
	}
	width := len(matrix[0])
	if width == 0 {
		return
	}

	padding := (4 - (width * 3 % 4)) % 4
	rowsize := (width * 3) + padding
	imagesizeinbytes := rowsize * height

	dh.WidthInPixels = int32(width)
	dh.HeightInPixels = int32(height)
	dh.ImageSizeInBytes = uint32(imagesizeinbytes)
	bh.FileSizeInBytes = uint32(imagesizeinbytes) + bh.HeaderSize
}
