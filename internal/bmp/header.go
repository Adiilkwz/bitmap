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

type BMPData struct {
	FileHeader       *BitmapFileHeader
	DIBHeader        *DIBHeader
	ExtraHeaderBytes []byte // Лишние байты DIB заголовка
	Pixels           [][]image.Pixel
}
