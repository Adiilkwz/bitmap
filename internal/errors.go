package internal

import "errors"

// File Validation Errors
var (
	ErrFileTooShort         = errors.New("file is too small")
	ErrDeclaredSizeMismatch = errors.New("file's delared size does not match real file size")
	ErrDIBInvalidSize       = errors.New("file's delared DIB header size is not valid")
	ErrBitsPerPixel         = errors.New("expected 24 bits per pixel")
	ErrInvalidSignature     = errors.New("not a BMP file")
	ErrCompressedFile       = errors.New("compression is not supported")
	ErrInvalidWidth         = errors.New("invalid image width. must be greater than 0")
	ErrInvalidHeight        = errors.New("invalid image height. can't be equal to 0")
	ErrFileTooLarge         = errors.New("image is too large")
	ErrInvalidOffset        = errors.New("invalid offset. must be >= 54 and <= file size")
)

// Crop Function Errors
var (
	ErrNoParamsCrop   = errors.New("Error: not provided params for crop")
	ErrTooManyParams  = errors.New("Error too many values")
	ErrNegativeOffset = errors.New("Error: offsetX or offsetY cant be negative")
	ErrCropOutOfImage = errors.New("Error: cant crop out of image")
	ErrNegativeSize   = errors.New("Height or widdth cant be negative")
)

// Rotate Function Errors
var (
	ErrInvalidAngle    = errors.New("right (clockwise), 90, 180, 270, left, -90, -180, -270.")
	ErrUnsoportedAngle = errors.New("Error: angle is not supported")
)

// Mirror Function Errors
var (
	ErrNoRotatingDirecton = errors.New("Error: Didn`t provided a direction to rotating")
)

// Filter Functions Errors
var (
	ErrInvalidFilterValue = errors.New("invalid filter value")
)

// Apply Errors
var (
	ErrUknownOperator = errors.New("unknown operation")
)
