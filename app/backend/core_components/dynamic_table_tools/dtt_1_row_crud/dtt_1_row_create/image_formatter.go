// image_formatter.go
// Image processing utilities for resizing uploaded images proportionally or to a fixed frame.
// Bridges the file upload path and the filesystem with format-aware scaling (WebP, JPEG, PNG).
// Exists to enforce max-dimension constraints on uploaded images before storage.

package dtt_1_row_create

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

	"easelect/backend/core_components/media_utils"

	webp "github.com/chai2010/webp" // WebP encoding
	"github.com/disintegration/imaging"
	xwebp "golang.org/x/image/webp"
)

// displayVariantJPEGQuality keeps sized JPEG variants visually close to typical
// camera and web originals; the imaging default of 95 often made a downscaled
// variant heavier than the original it was derived from.
const displayVariantJPEGQuality = 85

const (
	maxDecodedImageDimension        = 16_384
	maxDecodedImagePixels    uint64 = 40_000_000
	maxDecodedImageBytes     uint64 = 256 << 20
	estimatedBytesPerPixel   uint64 = 8
)

// CreateImageDisplayVariant creates one stored display variant for uploaded images.
// Between: upload/media repair flows -> ResizeImageMaxDimension or passthrough storage.
// Why: Keeps browser-displayable formats working even when local Go decoders cannot resize them yet.
// The variant appears at destinationPath only when complete: storage requests may
// generate it on demand, so a failed or concurrent write must never be served.
func CreateImageDisplayVariant(sourcePath, destinationPath string, maxDimension int) error {
	return publishDisplayVariantAtomically(destinationPath, func(temporaryPath string) error {
		// A source that already fits is stored unchanged: upscaling only adds bytes.
		if shouldCopySourceAsDisplayVariant(sourcePath) || sourceFitsWithinDimension(sourcePath, maxDimension) {
			return copySourceAsDisplayVariant(sourcePath, temporaryPath)
		}
		if err := ResizeImageMaxDimension(sourcePath, temporaryPath, maxDimension); err != nil {
			return err
		}
		// A display variant exists to transfer fewer bytes. When re-encoding a
		// strongly compressed original produces a heavier file, serve the original.
		if fileLargerThan(temporaryPath, sourcePath) {
			return copySourceAsDisplayVariant(sourcePath, temporaryPath)
		}
		return nil
	})
}

// publishDisplayVariantAtomically writes a variant through a same-folder
// temporary file and renames it into place only after write succeeds.
func publishDisplayVariantAtomically(destinationPath string, write func(temporaryPath string) error) error {
	if err := os.MkdirAll(filepath.Dir(destinationPath), 0o755); err != nil {
		return fmt.Errorf("failed to create display variant directory: %w", err)
	}
	// Keep the extension: the encoders choose the output format from it.
	temporary, err := os.CreateTemp(filepath.Dir(destinationPath), ".variant-*"+filepath.Ext(destinationPath))
	if err != nil {
		return fmt.Errorf("failed to create temporary display variant: %w", err)
	}
	temporaryPath := temporary.Name()
	temporary.Close()
	defer os.Remove(temporaryPath)

	if err := write(temporaryPath); err != nil {
		return err
	}
	if err := os.Chmod(temporaryPath, 0o644); err != nil {
		return fmt.Errorf("failed to set display variant permissions: %w", err)
	}
	if err := os.Rename(temporaryPath, destinationPath); err != nil {
		return fmt.Errorf("failed to publish display variant: %w", err)
	}
	return nil
}

// ResizeImageMaxDimension scales an image so its longest side is maxDimension pixels.
// Between: validated source images and format-aware thumbnail files on disk.
// Why: Produces bounded display variants while preserving the source aspect ratio.
func ResizeImageMaxDimension(sourcePath, destinationPath string, maxDimension int) error {
	if err := validateImageDecodeBudget(sourcePath); err != nil {
		return err
	}

	sourceImage, err := decodeSourceImage(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to open source image %q: %w", sourcePath, err)
	}

	sourceWidth := sourceImage.Bounds().Dx()
	sourceHeight := sourceImage.Bounds().Dy()

	var resizedImage image.Image
	if sourceWidth >= sourceHeight {
		resizedImage = imaging.Resize(sourceImage, maxDimension, 0, imaging.Lanczos)
	} else {
		resizedImage = imaging.Resize(sourceImage, 0, maxDimension, imaging.Lanczos)
	}

	// Ensure the destination directory exists before opening the output file.
	if err := os.MkdirAll(filepath.Dir(destinationPath), 0o755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// Encode WebP separately because imaging does not provide a WebP encoder.
	if strings.EqualFold(filepath.Ext(destinationPath), ".webp") {
		f, err := os.Create(destinationPath)
		if err != nil {
			return fmt.Errorf("failed to create destination file: %w", err)
		}
		defer f.Close()

		options := &webp.Options{
			Lossless: false,
			Quality:  85,
		}
		if err := webp.Encode(f, resizedImage, options); err != nil {
			return fmt.Errorf("webp encode failed: %w", err)
		}
		return nil
	}

	// imaging handles the remaining registered formats (JPEG, PNG, GIF, TIFF, BMP).
	if err := imaging.Save(resizedImage, destinationPath, imaging.JPEGQuality(displayVariantJPEGQuality)); err != nil {
		return fmt.Errorf("failed to save image: %w", err)
	}
	return nil
}

// ErrImageTooSmallForFrame reports a source smaller than half of the requested frame.
var ErrImageTooSmallForFrame = errors.New("image is smaller than half of the requested frame")

// CreateImageCoverVariant crops an image around its centre to exactly width × height.
// Between: link-preview uploads (K68) and the one variant every page head points to.
// Why: preview services show a fixed 1.91:1 frame. Cropping on the server lets the
// administrator see exactly what each service will show, and the page head can state
// the real dimensions. A source smaller than half the frame on either side is refused
// with ErrImageTooSmallForFrame, so a tiny picture is never blown up into a blur.
// The format follows destinationPath's extension (PNG or JPEG). A JPEG's orientation tag
// is applied before measuring and cropping, as browsers show it, so a phone photo is
// shared upright and the size check sees the picture the administrator saw.
func CreateImageCoverVariant(sourcePath, destinationPath string, width, height int) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("cover frame must be positive, got %dx%d", width, height)
	}
	if err := validateImageDecodeBudget(sourcePath); err != nil {
		return err
	}
	sourceImage, err := decodeOrientedSourceImage(sourcePath)
	if err != nil {
		return err
	}
	if bounds := sourceImage.Bounds(); bounds.Dx()*2 < width || bounds.Dy()*2 < height {
		return fmt.Errorf("%w: %dx%d for %dx%d", ErrImageTooSmallForFrame, bounds.Dx(), bounds.Dy(), width, height)
	}
	return publishDisplayVariantAtomically(destinationPath, func(temporaryPath string) error {
		cropped := imaging.Fill(sourceImage, width, height, imaging.Center, imaging.Lanczos)
		if err := imaging.Save(cropped, temporaryPath, imaging.JPEGQuality(displayVariantJPEGQuality)); err != nil {
			return fmt.Errorf("failed to save cover variant: %w", err)
		}
		return nil
	})
}

// decodeOrientedSourceImage is decodeSourceImage with a JPEG's orientation tag applied.
// WebP keeps its own decoder; the formats a share image accepts are PNG and JPEG.
func decodeOrientedSourceImage(sourcePath string) (image.Image, error) {
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open source image %q: %w", sourcePath, err)
	}
	isWebP, err := readerHasWebPHeader(sourceFile)
	sourceFile.Close()
	if err != nil {
		return nil, fmt.Errorf("failed to inspect source image %q: %w", sourcePath, err)
	}
	if isWebP {
		return decodeSourceImage(sourcePath)
	}
	decodedImage, err := imaging.Open(sourcePath, imaging.AutoOrientation(true))
	if err != nil {
		return nil, fmt.Errorf("failed to open source image %q: %w", sourcePath, err)
	}
	return decodedImage, nil
}

// decodeSourceImage routes WebP input explicitly through x/image's patched decoder.
// Between: validated upload files and the in-memory image used by the resizer.
// Why: The CGO encoder dependency also registers a decoder, so generic dispatch is unsafe for WebP.
func decodeSourceImage(sourcePath string) (image.Image, error) {
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open source image %q: %w", sourcePath, err)
	}
	defer sourceFile.Close()

	isWebP, err := readerHasWebPHeader(sourceFile)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect source image %q: %w", sourcePath, err)
	}
	if isWebP {
		decodedImage, err := xwebp.Decode(sourceFile)
		if err != nil {
			return nil, fmt.Errorf("failed to decode WebP source image %q: %w", sourcePath, err)
		}
		return decodedImage, nil
	}

	decodedImage, err := imaging.Open(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open source image %q: %w", sourcePath, err)
	}
	return decodedImage, nil
}

// validateImageDecodeBudget inspects image dimensions without decoding the full pixel buffer.
// Between: stored upload files and imaging.Open's format-specific decoders.
// Why: Rejects decompression bombs and pathological dimensions before expensive allocations.
func validateImageDecodeBudget(sourcePath string) error {
	config, err := readImageConfig(sourcePath)
	if err != nil {
		return err
	}
	return validateImageDimensionsWithinDecodeBudget(config.Width, config.Height)
}

// readImageConfig reads image dimensions from the header without decoding pixels.
func readImageConfig(sourcePath string) (image.Config, error) {
	return media_utils.ReadImageConfig(sourcePath)
}

// sourceFitsWithinDimension reports whether a readable image already has a
// longest side of at most maxDimension. Unreadable headers return false so the
// resize path reports the actual error.
func sourceFitsWithinDimension(sourcePath string, maxDimension int) bool {
	config, err := readImageConfig(sourcePath)
	if err != nil {
		return false
	}
	return config.Width > 0 && config.Height > 0 &&
		config.Width <= maxDimension && config.Height <= maxDimension
}

// fileLargerThan reports whether candidatePath holds more bytes than referencePath.
// Unreadable files return false so callers keep the file they already produced.
func fileLargerThan(candidatePath, referencePath string) bool {
	candidate, candidateErr := os.Stat(candidatePath)
	reference, referenceErr := os.Stat(referencePath)
	return candidateErr == nil && referenceErr == nil && candidate.Size() > reference.Size()
}

// readerHasWebPHeader detects RIFF/WebP independently of the file extension and rewinds the reader.
func readerHasWebPHeader(reader io.ReadSeeker) (bool, error) {
	header := make([]byte, 12)
	bytesRead, readErr := io.ReadFull(reader, header)
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		return false, readErr
	}
	if _, err := reader.Seek(0, io.SeekStart); err != nil {
		return false, err
	}

	return bytesRead == len(header) &&
		string(header[0:4]) == "RIFF" &&
		string(header[8:12]) == "WEBP", nil
}

// validateImageDimensionsWithinDecodeBudget applies overflow-safe pixel and memory limits.
// Between: image format metadata and the full decoder allocation boundary.
// Why: Keeps malformed or highly compressed uploads within a bounded server working set.
func validateImageDimensionsWithinDecodeBudget(width, height int) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("image dimensions must be positive, got %dx%d", width, height)
	}
	if width > maxDecodedImageDimension || height > maxDecodedImageDimension {
		return fmt.Errorf(
			"image dimensions %dx%d exceed maximum dimension %d",
			width,
			height,
			maxDecodedImageDimension,
		)
	}

	widthPixels := uint64(width)
	heightPixels := uint64(height)
	if widthPixels > maxDecodedImagePixels/heightPixels {
		return fmt.Errorf(
			"image dimensions %dx%d exceed maximum pixel count %d",
			width,
			height,
			maxDecodedImagePixels,
		)
	}

	pixelCount := widthPixels * heightPixels
	if pixelCount > maxDecodedImageBytes/estimatedBytesPerPixel {
		return fmt.Errorf(
			"image dimensions %dx%d exceed decoded memory budget %d bytes",
			width,
			height,
			maxDecodedImageBytes,
		)
	}

	return nil
}

func shouldCopySourceAsDisplayVariant(sourcePath string) bool {
	switch strings.TrimPrefix(strings.ToLower(filepath.Ext(sourcePath)), ".") {
	case "avif", "heic", "heif":
		return true
	default:
		return false
	}
}

func copySourceAsDisplayVariant(sourcePath, destinationPath string) error {
	if err := os.MkdirAll(filepath.Dir(destinationPath), 0o755); err != nil {
		return fmt.Errorf("failed to create display variant directory: %w", err)
	}

	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to open display variant source: %w", err)
	}
	defer sourceFile.Close()

	destinationFile, err := os.Create(destinationPath)
	if err != nil {
		return fmt.Errorf("failed to create display variant file: %w", err)
	}
	defer destinationFile.Close()

	if _, err := io.Copy(destinationFile, sourceFile); err != nil {
		return fmt.Errorf("failed to copy display variant file: %w", err)
	}
	return nil
}
