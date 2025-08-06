# Image Optimizer CLI

Webサイト向けの画像最適化CLIツールです。画像をリサイズしてWebP形式に変換し、ファイルサイズを削減します。

## 機能

- 🖼️ JPEG、PNG画像のWebP変換
- 📏 最大サイズに基づく自動リサイズ
- 📁 単一ファイル・ディレクトリ一括処理
- 📊 圧縮率とファイルサイズ削減の統計表示
- 🎯 品質設定による圧縮レベル調整

## インストール

```bash
git clone <repository-url>
cd image_optim
go build -o image_optim
```

## 使用方法

### 基本的な使用法

```bash
# 単一ファイルの処理
./image_optim -i input.jpg -o output.webp

# ディレクトリの一括処理
./image_optim -i ./images -o ./optimized

# 最大サイズと品質を指定
./image_optim -i ./images -o ./optimized -s 1280 -q 85
```

### オプション

- `-i, --input`: 入力ファイルまたはディレクトリのパス（必須）
- `-o, --output`: 出力ファイルまたはディレクトリのパス（必須）
- `-s, --max-size`: 最大画像サイズ（ピクセル、デフォルト: 1920）
- `-q, --quality`: WebP品質（1-100、デフォルト: 80）

### 使用例

#### 単一ファイルの処理
```bash
./image_optim -i photo.jpg -o photo_optimized.webp -s 1200 -q 90
```

#### ディレクトリの一括処理
```bash
./image_optim -i ./src/images -o ./dist/images -s 1920 -q 80
```

## 出力例

```
🖼️  画像最適化ツールを開始します...
📥 入力: ./test_images
📤 出力: ./optimized
📏 最大サイズ: 1920px
🎯 品質: 80%

📁 ディレクトリを処理中: ./test_images
🔄 処理中: image1.jpg
   📋 形式: jpeg, サイズ: 4000x3000
   📏 リサイズ: 4000x3000 → 1920x1440
   💾 2.5 MB → 245.6 KB (90.2% 削減)
   ✅ 出力: ./optimized/image1.webp

🔄 処理中: image2.png
   📋 形式: png, サイズ: 1500x1000
   💾 1.8 MB → 156.2 KB (91.3% 削減)
   ✅ 出力: ./optimized/image2.webp

📊 処理統計:
   📁 処理ファイル数: 2
   ⏱️  処理時間: 1.234s
   📦 元のサイズ: 4.3 MB
   📦 変換後サイズ: 401.8 KB
   🎯 総圧縮率: 90.7%
   💰 削減サイズ: 3.9 MB

✅ 画像最適化が完了しました！
```

## サポートされるファイル形式

- **入力**: JPEG (.jpg, .jpeg), PNG (.png), WebP (.webp)
- **出力**: WebP (.webp)

## 技術仕様

- Go 1.24+
- 使用ライブラリ:
  - `github.com/chai2010/webp`: WebPエンコード/デコード
  - `github.com/nfnt/resize`: 高品質画像リサイズ
  - `github.com/spf13/cobra`: CLI フレームワーク

## ライセンス

MIT License
