package mirror

import (
	"bitmap/internal_old/cli"
	"encoding/binary"
	"fmt"
	"os"
)

func mirror() {
	parse := cli.ParseFlags()
	if len(os.Args) < 2 {
		cli.Usage()
		os.Exit(1)
	}
	outputFile := "output_mirrored_bmp"
	filename := os.Args[1]
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()
	if parse.MirrorFlag {
		// Читаем заголовок BMP (54 байта)
		header := make([]byte, 54)
		if _, err := file.Read(header); err != nil {
			panic(err)
		}

		// Проверяем сигнатуру
		if string(header[0:2]) != "BM" {
			panic("Not a BMP file")
		}

		// Размер, смещение данных
		offset := int(binary.LittleEndian.Uint32(header[10:14]))
		width := int(int32(binary.LittleEndian.Uint32(header[18:22])))
		fmt.Println(int16(binary.LittleEndian.Uint16(header[28:30])))
		fmt.Println("Width:", width)
		heightRaw := int(int32(binary.LittleEndian.Uint32(header[22:26])))
		height := heightRaw
		topDown := false
		if height < 0 {
			topDown = true
			height = -height
		}

		// Количество байт на строку (с учётом padding до 4)
		rowSize := (width*3 + 3) &^ 3

		// Чтение пикселей
		pixelData := make([]byte, rowSize*height)
		if n, err := file.ReadAt(pixelData, int64(offset)); err != nil || n != len(pixelData) {
			panic("Failed to read pixel data")
		}

		// Буфер для зеркалирования
		mirrored := make([]byte, len(pixelData))

		// Отзеркаливаем каждую строку
		for y := 0; y < height; y++ {
			var srcRow int
			if topDown {
				srcRow = y
			} else {
				srcRow = height - 1 - y
			}
			rowStart := srcRow * rowSize
			for x := 0; x < width; x++ {
				srcIndex := rowStart + x*3
				dstIndex := rowStart + (width-1-x)*3
				// копируем только RGB
				mirrored[dstIndex] = pixelData[srcIndex]
				mirrored[dstIndex+1] = pixelData[srcIndex+1]
				mirrored[dstIndex+2] = pixelData[srcIndex+2]
			}
			// padding остаётся без изменений
			for p := width * 3; p < rowSize; p++ {
				mirrored[rowStart+p] = pixelData[rowStart+p]
			}
		}

		// Создаём выходной файл
		out, err := os.Create(outputFile)
		if err != nil {
			panic(err)
		}
		defer out.Close()

		// Записываем заголовок
		if _, err := out.Write(header); err != nil {
			panic(err)
		}

		// Записываем пиксели
		if _, err := out.Write(mirrored); err != nil {
			panic(err)
		}

		fmt.Println("Mirroring completed successfully!")
	}
}
