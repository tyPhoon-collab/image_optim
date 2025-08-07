package main

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestProcessFile_JPGtoWebP(t *testing.T) {
	input := filepath.Join("test_data", "input", "test.jpg")
	output := filepath.Join("test_data", "output", "test_out.webp")
	os.Remove(output)

	p := NewImageProcessor(800, 80)
	stats := &ProcessStats{}
	err := p.processFile(input, output, stats)
	if err != nil {
		t.Fatalf("processFile failed: %v", err)
	}

	if _, err := os.Stat(output); err != nil {
		t.Errorf("output file not created: %v", err)
	}
}

func TestResizeImage_SmallerThanMax(t *testing.T) {
	input := filepath.Join("test_data", "input", "test.jpg")
	file, err := os.Open(input)
	if err != nil {
		t.Fatalf("failed to open input: %v", err)
	}
	defer file.Close()

	img, _, err := decodeImage(file)
	if err != nil {
		t.Fatalf("failed to decode image: %v", err)
	}

	p := NewImageProcessor(2000, 80) // 大きめmaxSize
	resized := p.resizeImage(img)
	if resized.Bounds() != img.Bounds() {
		t.Errorf("image should not be resized if smaller than maxSize")
	}
}

func decodeImage(file *os.File) (image.Image, string, error) {
	return image.Decode(file)
}
