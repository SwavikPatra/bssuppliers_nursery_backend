package config

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
)

const (
	// MaxImageWidth is the maximum width for compressed images
	MaxImageWidth = 1920
	// MaxImageHeight is the maximum height for compressed images
	MaxImageHeight = 1080
	// CompressionQuality is the quality level for JPEG compression (0-100)
	CompressionQuality = 80
)

// CompressImage compresses an image file and returns the compressed data
// Converts images to JPEG for optimal compression and resizes if necessary
func CompressImage(fileData []byte, filename string) ([]byte, string, error) {
	// Decode the image
	img, format, err := image.Decode(bytes.NewReader(fileData))
	if err != nil {
		return nil, "", fmt.Errorf("failed to decode image: %w", err)
	}

	bounds := img.Bounds()
	width := bounds.Max.X - bounds.Min.X
	height := bounds.Max.Y - bounds.Min.Y

	// Resize if necessary
	if width > MaxImageWidth || height > MaxImageHeight {
		img = resizeImage(img, MaxImageWidth, MaxImageHeight)
	}

	// Compress as JPEG
	compressedBuf := new(bytes.Buffer)
	err = jpeg.Encode(compressedBuf, img, &jpeg.Options{Quality: CompressionQuality})
	if err != nil {
		return nil, "", fmt.Errorf("failed to compress image: %w", err)
	}

	// Generate new filename with .jpg extension (unless it's already webp)
	ext := filepath.Ext(filename)
	nameWithoutExt := strings.TrimSuffix(filename, ext)

	newExt := ".jpg"
	if format == "webp" {
		newExt = ".webp"
	}

	newFilename := nameWithoutExt + newExt

	return compressedBuf.Bytes(), newFilename, nil
}

// resizeImage resizes the image to fit within maxWidth and maxHeight while maintaining aspect ratio
func resizeImage(img image.Image, maxWidth, maxHeight int) image.Image {
	bounds := img.Bounds()
	width := bounds.Max.X - bounds.Min.X
	height := bounds.Max.Y - bounds.Min.Y

	// Calculate new dimensions maintaining aspect ratio
	newWidth := width
	newHeight := height

	if width > maxWidth {
		newWidth = maxWidth
		newHeight = (height * maxWidth) / width
	}

	if newHeight > maxHeight {
		newHeight = maxHeight
		newWidth = (newWidth * maxHeight) / newHeight
	}

	// Use simple nearest neighbor resizing
	return resizeNearest(img, newWidth, newHeight)
}

// resizeNearest performs nearest neighbor image resizing
func resizeNearest(img image.Image, newWidth, newHeight int) image.Image {
	bounds := img.Bounds()
	oldWidth := bounds.Max.X - bounds.Min.X
	oldHeight := bounds.Max.Y - bounds.Min.Y

	resized := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	xRatio := float64(oldWidth) / float64(newWidth)
	yRatio := float64(oldHeight) / float64(newHeight)

	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			srcX := int(float64(x) * xRatio)
			srcY := int(float64(y) * yRatio)
			resized.Set(x, y, img.At(bounds.Min.X+srcX, bounds.Min.Y+srcY))
		}
	}

	return resized
}

// IsImageFile checks if the file is an image based on MIME type
func IsImageFile(file *multipart.FileHeader) bool {
	validMimes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,
	}

	contentType := file.Header.Get("Content-Type")
	return validMimes[contentType]
}

// CompressImageFromReader compresses an image from a reader and returns compressed data with new filename
func CompressImageFromReader(reader io.Reader, filename string) ([]byte, string, error) {
	fileData, err := io.ReadAll(reader)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read file: %w", err)
	}

	return CompressImage(fileData, filename)
}
