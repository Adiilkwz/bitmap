package internal

import "errors"

// File Validation Errors
var (
	ErrFileTooShort         = errors.New("file is too small")
	ErrDeclaredSizeMismatch = errors.New("file's delared size does not match real file size")
	ErrDIBInvalidSize       = errors.New("file's delared DIB header size is not valid")
	ErrBitsPerPixel         = errors.New("expected 24 bits per pixel")
	ErrInvalidSignature     = errors.New("excpected BM signature")
	ErrCompressedFile       = errors.New("compression is not supported")
	ErrInvalidWidth         = errors.New("invalid image width. must be greater than 0")
	ErrInvalidHeight        = errors.New("invalid image height. can't be equal to 0")
	ErrFileTooLarge         = errors.New("image is too large")
	ErrInvalidOffset        = errors.New("invalid offset. must be >= 54 and <= file size")
)
