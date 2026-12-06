// image_formatter_test.go
// Verifies image decode budgets and lossless WebP decoding through display variants.
// Bridges synthetic headers and real image pixels with the upload image formatter.
// Exists to cover the WebP decoder and prevent image allocation regressions.

package dtt_1_row_create

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	webp "github.com/chai2010/webp"
	"github.com/disintegration/imaging"
)

func TestValidateImageDimensionsWithinDecodeBudget(t *testing.T) {
	tests := []struct {
		name        string
		width       int
		height      int
		wantErrPart string
	}{
		{name: "ordinary camera image", width: 6000, height: 4000},
		{name: "non-positive dimension", width: 0, height: 4000, wantErrPart: "must be positive"},
		{name: "single dimension too large", width: maxDecodedImageDimension + 1, height: 1, wantErrPart: "maximum dimension"},
		{name: "pixel count too large", width: 8000, height: 6000, wantErrPart: "maximum pixel count"},
		{name: "decoded memory too large", width: 7000, height: 5000, wantErrPart: "decoded memory budget"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateImageDimensionsWithinDecodeBudget(test.width, test.height)
			if test.wantErrPart == "" {
				if err != nil {
					t.Fatalf("validateImageDimensionsWithinDecodeBudget returned error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantErrPart) {
				t.Fatalf("error = %v, want substring %q", err, test.wantErrPart)
			}
		})
	}
}

func TestWebPInputUsesMagicHeaderInsteadOfFilenameExtension(t *testing.T) {
	tempDir := t.TempDir()
	sourcePath := filepath.Join(tempDir, "source.png")
	webPPath := filepath.Join(tempDir, "encoded.webp")
	disguisedPath := filepath.Join(tempDir, "disguised.png")

	sourceFile, err := os.Create(sourcePath)
	if err != nil {
		t.Fatalf("create source image: %v", err)
	}
	sourceImage := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	sourceImage.Set(0, 0, color.NRGBA{R: 255, A: 255})
	sourceImage.Set(1, 0, color.NRGBA{B: 255, A: 255})
	if err := png.Encode(sourceFile, sourceImage); err != nil {
		_ = sourceFile.Close()
		t.Fatalf("encode source PNG: %v", err)
	}
	if err := sourceFile.Close(); err != nil {
		t.Fatalf("close source image: %v", err)
	}

	if err := ResizeImageMaxDimension(sourcePath, webPPath, 2); err != nil {
		t.Fatalf("encode WebP fixture: %v", err)
	}
	if err := os.Rename(webPPath, disguisedPath); err != nil {
		t.Fatalf("rename WebP fixture: %v", err)
	}

	if err := validateImageDecodeBudget(disguisedPath); err != nil {
		t.Fatalf("validate disguised WebP budget: %v", err)
	}
	decodedImage, err := decodeSourceImage(disguisedPath)
	if err != nil {
		t.Fatalf("decode disguised WebP: %v", err)
	}
	if got := decodedImage.Bounds().Size(); got.X != 2 || got.Y != 1 {
		t.Fatalf("decoded WebP size = %v, want (2,1)", got)
	}
}

func TestLosslessWebPDecodesAndCreatesDisplayVariant(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 16, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 16; x++ {
			source.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 37), G: uint8(y * 53), B: uint8(x * y * 19), A: 255})
		}
	}
	var fixture bytes.Buffer
	if err := webp.Encode(&fixture, source, &webp.Options{Lossless: true}); err != nil {
		t.Fatalf("encode lossless WebP fixture: %v", err)
	}
	// VP8L selects x/image's lossless decoder, the path affected by GO-2026-6222.
	if data := fixture.Bytes(); len(data) < 16 || string(data[12:16]) != "VP8L" {
		t.Fatal("fixture must contain a lossless VP8L chunk")
	}
	tempDir := t.TempDir()
	sourcePath := filepath.Join(tempDir, "lossless.webp")
	if err := os.WriteFile(sourcePath, fixture.Bytes(), 0o644); err != nil {
		t.Fatalf("write lossless WebP: %v", err)
	}
	decoded, err := decodeSourceImage(sourcePath)
	if err != nil {
		t.Fatalf("decode lossless WebP through image formatter: %v", err)
	}
	if decoded.Bounds() != source.Bounds() {
		t.Fatalf("decoded bounds = %v, want %v", decoded.Bounds(), source.Bounds())
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 16; x++ {
			if got := color.NRGBAModel.Convert(decoded.At(x, y)); got != source.NRGBAAt(x, y) {
				t.Fatalf("decoded pixel (%d,%d) = %v, want %v", x, y, got, source.NRGBAAt(x, y))
			}
		}
	}
	variantPath := filepath.Join(tempDir, "4", "lossless.webp")
	if err := CreateImageDisplayVariant(sourcePath, variantPath, 4); err != nil {
		t.Fatalf("create lossless WebP display variant: %v", err)
	}
	variant, err := decodeSourceImage(variantPath)
	if err != nil {
		t.Fatalf("decode display variant: %v", err)
	}
	if got := variant.Bounds().Size(); got != image.Pt(4, 2) {
		t.Fatalf("display variant size = %v, want (4,2)", got)
	}
}

func TestResizeImageMaxDimensionRejectsOversizedHeaderBeforeDecode(t *testing.T) {
	tempDir := t.TempDir()
	sourcePath := filepath.Join(tempDir, "oversized.png")
	destinationPath := filepath.Join(tempDir, "400", "oversized.png")
	writePNGHeader(t, sourcePath, 7000, 5000)

	err := ResizeImageMaxDimension(sourcePath, destinationPath, 400)
	if err == nil || !strings.Contains(err.Error(), "decoded memory budget") {
		t.Fatalf("ResizeImageMaxDimension error = %v, want decoded memory budget rejection", err)
	}
	if _, statErr := os.Stat(destinationPath); !os.IsNotExist(statErr) {
		t.Fatalf("destination file should not exist after budget rejection; stat error = %v", statErr)
	}
}

func writePNGHeader(t *testing.T, path string, width, height uint32) {
	t.Helper()

	data := make([]byte, 13)
	binary.BigEndian.PutUint32(data[0:4], width)
	binary.BigEndian.PutUint32(data[4:8], height)
	data[8] = 8 // bit depth
	data[9] = 6 // RGBA color type

	chunkTypeAndData := append([]byte("IHDR"), data...)
	fileBytes := append([]byte{}, 0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n')
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(data)))
	fileBytes = append(fileBytes, length...)
	fileBytes = append(fileBytes, chunkTypeAndData...)
	checksum := make([]byte, 4)
	binary.BigEndian.PutUint32(checksum, crc32.ChecksumIEEE(chunkTypeAndData))
	fileBytes = append(fileBytes, checksum...)

	if err := os.WriteFile(path, fileBytes, 0o644); err != nil {
		t.Fatalf("write PNG header: %v", err)
	}
}

func TestCreateImageDisplayVariantKeepsSmallerSourceWithoutUpscaling(t *testing.T) {
	tempDir := t.TempDir()
	sourcePath := filepath.Join(tempDir, "small.png")
	destinationPath := filepath.Join(tempDir, "2160", "small.png")
	source := image.NewRGBA(image.Rect(0, 0, 40, 20))
	// Varied pixels keep the downscaled PNG lighter than its source.
	for x := 0; x < 40; x++ {
		for y := 0; y < 20; y++ {
			source.Set(x, y, color.RGBA{R: uint8(x * 37), G: uint8(y * 53), B: uint8(x * y), A: 255})
		}
	}
	sourceFile, err := os.Create(sourcePath)
	if err != nil {
		t.Fatalf("create source: %v", err)
	}
	if err := png.Encode(sourceFile, source); err != nil {
		t.Fatalf("encode source: %v", err)
	}
	sourceFile.Close()

	if err := CreateImageDisplayVariant(sourcePath, destinationPath, 2160); err != nil {
		t.Fatalf("CreateImageDisplayVariant returned error: %v", err)
	}
	sourceBytes, _ := os.ReadFile(sourcePath)
	variantBytes, err := os.ReadFile(destinationPath)
	if err != nil {
		t.Fatalf("read variant: %v", err)
	}
	if string(variantBytes) != string(sourceBytes) {
		t.Fatal("variant of an already-fitting source must reuse the source bytes, not upscale")
	}

	resizedPath := filepath.Join(tempDir, "10", "small.png")
	if err := CreateImageDisplayVariant(sourcePath, resizedPath, 10); err != nil {
		t.Fatalf("downscale returned error: %v", err)
	}
	resized, err := readImageConfig(resizedPath)
	if err != nil || resized.Width != 10 || resized.Height != 5 {
		t.Fatalf("downscaled config = %+v, err = %v; want 10x5", resized, err)
	}
}

func TestCreateImageDisplayVariantServesSourceWhenResizeWouldBeHeavier(t *testing.T) {
	tempDir := t.TempDir()
	source := image.NewRGBA(image.Rect(0, 0, 1200, 800))
	for x := 0; x < 1200; x++ {
		for y := 0; y < 800; y++ {
			source.Set(x, y, color.RGBA{R: uint8(x ^ y), G: uint8(x * 3), B: uint8(y * 7), A: 255})
		}
	}
	// A strongly compressed original: re-encoding its downscale at display quality adds bytes.
	sourcePath := filepath.Join(tempDir, "compressed.jpg")
	if err := imaging.Save(source, sourcePath, imaging.JPEGQuality(5)); err != nil {
		t.Fatalf("save source: %v", err)
	}
	destinationPath := filepath.Join(tempDir, "1000", "compressed.jpg")

	if err := CreateImageDisplayVariant(sourcePath, destinationPath, 1000); err != nil {
		t.Fatalf("CreateImageDisplayVariant: %v", err)
	}
	sourceBytes, _ := os.ReadFile(sourcePath)
	variantBytes, _ := os.ReadFile(destinationPath)
	if !bytes.Equal(sourceBytes, variantBytes) {
		t.Fatalf("variant has %d bytes, source %d; a heavier resize must be replaced by the source",
			len(variantBytes), len(sourceBytes))
	}
}

func TestResizeImageMaxDimensionEncodesJPEGBelowDefaultQuality(t *testing.T) {
	tempDir := t.TempDir()
	source := image.NewRGBA(image.Rect(0, 0, 800, 600))
	for x := 0; x < 800; x++ {
		for y := 0; y < 600; y++ {
			source.Set(x, y, color.RGBA{R: uint8(x ^ y), G: uint8(x * 3), B: uint8(y * 7), A: 255})
		}
	}
	sourcePath := filepath.Join(tempDir, "photo.jpg")
	if err := imaging.Save(source, sourcePath, imaging.JPEGQuality(100)); err != nil {
		t.Fatalf("save source: %v", err)
	}
	defaultPath := filepath.Join(tempDir, "default.jpg")
	if err := imaging.Save(imaging.Resize(source, 300, 0, imaging.Lanczos), defaultPath); err != nil {
		t.Fatalf("save default-quality reference: %v", err)
	}
	variantPath := filepath.Join(tempDir, "300", "photo.jpg")
	if err := ResizeImageMaxDimension(sourcePath, variantPath, 300); err != nil {
		t.Fatalf("resize: %v", err)
	}
	if !fileLargerThan(defaultPath, variantPath) {
		t.Fatal("display variant JPEG should be lighter than the imaging default quality")
	}
}

// writeGradientImage writes a picture whose left half is red and right half blue, so a
// centred crop can be told from a squeeze or an off-centre crop.
func writeGradientImage(t *testing.T, path string, width, height int) {
	t.Helper()
	source := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if x < width/2 {
				source.Set(x, y, color.NRGBA{R: 255, A: 255})
			} else {
				source.Set(x, y, color.NRGBA{B: 255, A: 255})
			}
		}
	}
	if err := imaging.Save(source, path); err != nil {
		t.Fatal(err)
	}
}

func TestCreateImageCoverVariantCropsAroundTheCentreToTheExactFrame(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height int
		ext           string
	}{
		{"video frame 16:9 PNG", 1920, 1080, ".png"},
		{"tall JPEG", 800, 1200, ".jpg"},
		{"smallest accepted", 600, 315, ".png"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "original"+tc.ext)
			destination := filepath.Join(dir, "1200x630", "variant"+tc.ext)
			writeGradientImage(t, source, tc.width, tc.height)
			if err := CreateImageCoverVariant(source, destination, 1200, 630); err != nil {
				t.Fatal(err)
			}
			result, err := imaging.Open(destination)
			if err != nil {
				t.Fatal(err)
			}
			if bounds := result.Bounds(); bounds.Dx() != 1200 || bounds.Dy() != 630 {
				t.Fatalf("variant is %dx%d, want 1200x630", bounds.Dx(), bounds.Dy())
			}
			// A centred crop keeps the red/blue boundary in the middle.
			left, right := color.NRGBAModel.Convert(result.At(300, 315)).(color.NRGBA), color.NRGBAModel.Convert(result.At(900, 315)).(color.NRGBA)
			if left.R < 200 || left.B > 50 || right.B < 200 || right.R > 50 {
				t.Fatalf("crop is not centred: left %+v right %+v", left, right)
			}
			if strings.EqualFold(tc.ext, ".png") {
				content, err := os.ReadFile(destination)
				if err != nil || !bytes.HasPrefix(content, []byte("\x89PNG")) {
					t.Fatalf("a PNG source must give a PNG variant: %v", err)
				}
			}
		})
	}
}

func TestCreateImageCoverVariantRefusesPicturesSmallerThanHalfTheFrame(t *testing.T) {
	for _, size := range [][2]int{{599, 400}, {800, 314}, {128, 128}} {
		dir := t.TempDir()
		source := filepath.Join(dir, "small.png")
		destination := filepath.Join(dir, "1200x630", "small.png")
		writeGradientImage(t, source, size[0], size[1])
		err := CreateImageCoverVariant(source, destination, 1200, 630)
		if !errors.Is(err, ErrImageTooSmallForFrame) {
			t.Fatalf("%dx%d: err = %v, want ErrImageTooSmallForFrame", size[0], size[1], err)
		}
		if _, statErr := os.Stat(destination); !os.IsNotExist(statErr) {
			t.Fatalf("%dx%d: a refused picture left a variant behind", size[0], size[1])
		}
	}
}

// writeOrientedJPEG writes the gradient picture as a JPEG whose EXIF orientation is 6
// (shown rotated 90° clockwise), the way phones store portrait photos.
func writeOrientedJPEG(t *testing.T, path string, width, height int) {
	t.Helper()
	plain := filepath.Join(t.TempDir(), "plain.jpg")
	writeGradientImage(t, plain, width, height)
	content, err := os.ReadFile(plain)
	if err != nil || len(content) < 2 || content[0] != 0xFF || content[1] != 0xD8 {
		t.Fatalf("plain JPEG: %v", err)
	}
	// TIFF header (big-endian), one IFD entry: Orientation (0x0112), SHORT, count 1, value 6.
	tiff := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, 6, 0, 0, 0, 0, 0, 0, 0, 0}
	payload := append([]byte("Exif\x00\x00"), tiff...)
	segment := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(segment[2:], uint16(len(payload)+2))
	oriented := append(append(append([]byte{0xFF, 0xD8}, segment...), payload...), content[2:]...)
	if err := os.WriteFile(path, oriented, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCreateImageCoverVariantSharesAPhonePhotoUpright(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "phone.jpg")
	destination := filepath.Join(dir, "1200x630", "phone.jpg")
	// Stored 1300×620 with red left and blue right; shown 620×1300 with red on top.
	writeOrientedJPEG(t, source, 1300, 620)
	if err := CreateImageCoverVariant(source, destination, 1200, 630); err != nil {
		t.Fatal(err)
	}
	result, err := imaging.Open(destination)
	if err != nil {
		t.Fatal(err)
	}
	top := color.NRGBAModel.Convert(result.At(600, 60)).(color.NRGBA)
	bottom := color.NRGBAModel.Convert(result.At(600, 570)).(color.NRGBA)
	if top.R < 200 || top.B > 50 || bottom.B < 200 || bottom.R > 50 {
		t.Fatalf("the crop ignored the photo's orientation: top %+v bottom %+v", top, bottom)
	}
	// Shown 400×700, the same photo is too narrow even though it is stored 700×400.
	small := filepath.Join(dir, "small.jpg")
	writeOrientedJPEG(t, small, 700, 400)
	if err := CreateImageCoverVariant(small, filepath.Join(dir, "1200x630", "small.jpg"), 1200, 630); !errors.Is(err, ErrImageTooSmallForFrame) {
		t.Fatalf("the size check must use the shown orientation, err = %v", err)
	}
}
