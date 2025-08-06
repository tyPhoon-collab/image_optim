package main

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
)

var (
	input   string
	output  string
	maxSize int
	quality int
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "image_optim",
		Short: "Webサイト向けの画像最適化ツール",
		Long:  "画像をリサイズしてWebP形式に変換し、Webサイト向けに最適化するCLIツールです。",
		Run:   runOptimization,
	}

	rootCmd.Flags().StringVarP(&input, "input", "i", "", "入力ファイルまたはディレクトリのパス (必須)")
	rootCmd.Flags().StringVarP(&output, "output", "o", "", "出力ファイルまたはディレクトリのパス (必須)")
	rootCmd.Flags().IntVarP(&maxSize, "max-size", "s", 1920, "最大画像サイズ（ピクセル）")
	rootCmd.Flags().IntVarP(&quality, "quality", "q", 80, "WebP品質（1-100）")

	rootCmd.MarkFlagRequired("input")
	rootCmd.MarkFlagRequired("output")

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func runOptimization(cmd *cobra.Command, args []string) {
	fmt.Println("🖼️  画像最適化ツールを開始します...")
	fmt.Printf("📥 入力: %s\n", input)
	fmt.Printf("📤 出力: %s\n", output)
	fmt.Printf("📏 最大サイズ: %dpx\n", maxSize)
	fmt.Printf("🎯 品質: %d%%\n", quality)
	fmt.Println()

	processor := NewImageProcessor(maxSize, quality)

	if err := processor.Process(input, output); err != nil {
		log.Fatalf("❌ エラーが発生しました: %v", err)
	}

	fmt.Println("✅ 画像最適化が完了しました！")
}
