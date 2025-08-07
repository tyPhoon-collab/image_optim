package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
)

type ImageProcessor struct {
	maxSize int
	quality int
}

type ProcessStats struct {
	TotalFiles      int
	ProcessedFiles  int
	TotalSizeBefore int64
	TotalSizeAfter  int64
	StartTime       time.Time
}

func NewImageProcessor(maxSize, quality int) *ImageProcessor {
	return &ImageProcessor{
		maxSize: maxSize,
		quality: quality,
	}
}

func (p *ImageProcessor) Process(inputPath, outputPath string) error {
	stats := &ProcessStats{
		StartTime: time.Now(),
	}

	inputInfo, err := os.Stat(inputPath)
	if err != nil {
		return fmt.Errorf("入力パスの確認に失敗しました: %v", err)
	}

	if inputInfo.IsDir() {
		return p.processDirectory(inputPath, outputPath, stats)
	} else {
		return p.processFile(inputPath, outputPath, stats)
	}
}

func (p *ImageProcessor) processDirectory(inputDir, outputDir string, stats *ProcessStats) error {
	fmt.Printf("📁 ディレクトリを処理中: %s\n", inputDir)

	// 出力ディレクトリを作成
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("出力ディレクトリの作成に失敗しました: %v", err)
	}

	err := filepath.Walk(inputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if !p.isImageFile(path) {
			return nil
		}

		stats.TotalFiles++

		// 相対パスを取得
		relPath, err := filepath.Rel(inputDir, path)
		if err != nil {
			return err
		}

		// 出力パスを生成（拡張子を.webpに変更）
		outputFile := filepath.Join(outputDir, p.changeExtToWebp(relPath))
		outputFileDir := filepath.Dir(outputFile)

		// 出力ディレクトリを作成
		if err := os.MkdirAll(outputFileDir, 0755); err != nil {
			return fmt.Errorf("出力ディレクトリの作成に失敗しました: %v", err)
		}

		if err := p.processFile(path, outputFile, stats); err != nil {
			fmt.Printf("⚠️  ファイル処理に失敗: %s - %v\n", path, err)
			return nil // エラーが発生してもディレクトリ処理は続行
		}

		return nil
	})

	if err != nil {
		return err
	}

	// ディレクトリ処理完了後に統計情報を表示
	p.printFinalStats(stats)
	return nil
}

func (p *ImageProcessor) processFile(inputFile, outputFile string, stats *ProcessStats) error {
	if !p.isImageFile(inputFile) {
		return fmt.Errorf("サポートされていないファイル形式です: %s", inputFile)
	}

	// 単一ファイル処理の場合、出力パスが拡張子なしの場合は.webpを追加
	if filepath.Ext(outputFile) == "" {
		outputFile += ".webp"
	} else if !strings.HasSuffix(strings.ToLower(outputFile), ".webp") {
		outputFile = p.changeExtToWebp(outputFile)
	}

	fmt.Printf("🔄 処理中: %s\n", filepath.Base(inputFile))

	// ファイルサイズを取得
	inputInfo, err := os.Stat(inputFile)
	if err != nil {
		return err
	}
	stats.TotalSizeBefore += inputInfo.Size()

	// 画像ファイルを開く
	file, err := os.Open(inputFile)
	if err != nil {
		return fmt.Errorf("ファイルを開けませんでした: %v", err)
	}
	defer file.Close()

	// 画像をデコード
	img, format, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("画像のデコードに失敗しました: %v", err)
	}

	fmt.Printf("   📋 形式: %s, サイズ: %dx%d\n", format, img.Bounds().Dx(), img.Bounds().Dy())

	// 画像をリサイズ
	resizedImg := p.resizeImage(img)
	if resizedImg != img {
		fmt.Printf("   📏 リサイズ: %dx%d → %dx%d\n",
			img.Bounds().Dx(), img.Bounds().Dy(),
			resizedImg.Bounds().Dx(), resizedImg.Bounds().Dy())
	}

	// 出力ディレクトリを作成
	outputDir := filepath.Dir(outputFile)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("出力ディレクトリの作成に失敗しました: %v", err)
	}

	// WebPで保存
	outputFileHandle, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("出力ファイルの作成に失敗しました: %v", err)
	}
	defer outputFileHandle.Close()

	options := &webp.Options{
		Lossless: false,
		Quality:  float32(p.quality),
	}

	if err := webp.Encode(outputFileHandle, resizedImg, options); err != nil {
		return fmt.Errorf("WebPエンコードに失敗しました: %v", err)
	}

	// 出力ファイルサイズを取得
	outputInfo, err := os.Stat(outputFile)
	if err != nil {
		return err
	}
	stats.TotalSizeAfter += outputInfo.Size()
	stats.ProcessedFiles++

	// 圧縮率を表示
	compressionRatio := float64(inputInfo.Size()-outputInfo.Size()) / float64(inputInfo.Size()) * 100
	fmt.Printf("   💾 %s → %s (%.1f%% 削減)\n",
		formatFileSize(inputInfo.Size()),
		formatFileSize(outputInfo.Size()),
		compressionRatio)
	fmt.Printf("   ✅ 出力: %s\n\n", outputFile)

	// 統計情報を表示（単一ファイルの場合）
	if stats.TotalFiles == 0 {
		p.printFinalStats(stats)
	}

	return nil
}

func (p *ImageProcessor) resizeImage(img image.Image) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// 最大サイズより小さい場合はそのまま返す
	if width <= p.maxSize && height <= p.maxSize {
		return img
	}

	// アスペクト比を保持してリサイズ
	var newWidth, newHeight uint
	if width > height {
		newWidth = uint(p.maxSize)
		newHeight = uint(height * p.maxSize / width)
	} else {
		newHeight = uint(p.maxSize)
		newWidth = uint(width * p.maxSize / height)
	}

	return imaging.Resize(img, int(newWidth), int(newHeight), imaging.Lanczos)
}

func (p *ImageProcessor) isImageFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".webp"
}

func (p *ImageProcessor) changeExtToWebp(path string) string {
	ext := filepath.Ext(path)
	return strings.TrimSuffix(path, ext) + ".webp"
}

func (p *ImageProcessor) printFinalStats(stats *ProcessStats) {
	duration := time.Since(stats.StartTime)
	compressionRatio := float64(stats.TotalSizeBefore-stats.TotalSizeAfter) / float64(stats.TotalSizeBefore) * 100

	fmt.Println("📊 処理統計:")
	fmt.Printf("   📁 処理ファイル数: %d\n", stats.ProcessedFiles)
	fmt.Printf("   ⏱️  処理時間: %v\n", duration.Round(time.Millisecond))
	fmt.Printf("   📦 元のサイズ: %s\n", formatFileSize(stats.TotalSizeBefore))
	fmt.Printf("   📦 変換後サイズ: %s\n", formatFileSize(stats.TotalSizeAfter))
	fmt.Printf("   🎯 総圧縮率: %.1f%%\n", compressionRatio)
	fmt.Printf("   💰 削減サイズ: %s\n", formatFileSize(stats.TotalSizeBefore-stats.TotalSizeAfter))
}

func formatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
