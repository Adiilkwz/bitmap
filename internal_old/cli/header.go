package cli

import (
	"encoding/binary"
	"fmt"
	"os"
)

func HeaderInfo(filename string) {
	header := make([]byte, 54)

	file, err := os.Open(filename)
	if err != nil {
		return
	}
	defer file.Close()

	if _, err := file.Read(header); err != nil {
		return
	}

	filetype := string(header[0:2])
	filesizeinbytes := int(int32(binary.LittleEndian.Uint32(header[2:6])))
	headersize := int(int32(binary.LittleEndian.Uint32(header[10:14])))
	dibheadersize := int(int32(binary.LittleEndian.Uint32(header[14:18])))
	widthinpixels := int(int32(binary.LittleEndian.Uint32(header[18:22])))
	heightinpixels := int(int32(binary.LittleEndian.Uint32(header[22:26])))
	pixelsizeinbits := int(int16(binary.LittleEndian.Uint16(header[28:30])))
	imagesizeinbytes := int(int32(binary.LittleEndian.Uint32(header[34:38])))

	fmt.Println("BMP HEADER:", "\n- FileType", filetype, "\n- FileSizeInBytes:", filesizeinbytes, "\n- Headersize", headersize,
		"\nDIB Header:", "\n- DibHeaderSize", dibheadersize, "\n- WidthInPixels", widthinpixels, "\n- HeightInPixels", heightinpixels, "\n- PixelSizeInBits", pixelsizeinbits,
		"\n- ImageSizeInBytes", imagesizeinbytes)
}
