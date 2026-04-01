package utilities

import (
	"blok/pkg/constants"
	"blok/pkg/errlst"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/chai2010/webp"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"golang.org/x/image/bmp"
)

func SaveImages(c *fiber.Ctx, field string, folder string) ([]string, []string, error) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, nil, fmt.Errorf("error reading multipart form: %w", err)
	}

	files := form.File[field]
	if len(files) == 0 {
		return nil, nil, fmt.Errorf("no files provided for field %s", field)
	}

	var webpPaths []string
	var originalPaths []string

	uploadDir := filepath.Join(".", "uploads", folder)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, nil, fmt.Errorf("error creating directory in SaveImages: %w", err)
	}

	for _, file := range files {
		// check file size
		if file.Size > constants.MaxFileSize {
			return nil, nil, errlst.ErrFileSizeExceedLimit
		}

		// ✅ Save original file first
		prefix := uuid.New().String()[:6]
		originalFileName, err := saveUploadedFile(file, uploadDir, prefix)
		if err != nil {
			return nil, nil, fmt.Errorf("error saving original file: %w", err)
		}

		originalPath := filepath.Join("/", folder, originalFileName)
		originalPaths = append(originalPaths, originalPath)

		// ✅ Reopen file for decoding (need a fresh reader)
		src, err := file.Open()
		if err != nil {
			return nil, nil, fmt.Errorf("error opening file: %w", err)
		}

		var img image.Image
		switch strings.ToLower(filepath.Ext(file.Filename)) {
		case string(Jpg), string(Jpeg):
			img, err = jpeg.Decode(src)
		case string(Png):
			img, err = png.Decode(src)
		case string(Bmp):
			img, err = bmp.Decode(src)
		default:
			src.Close()
			return nil, nil, fmt.Errorf("unsupported image format: %s", filepath.Ext(file.Filename))
		}
		src.Close()
		if err != nil {
			return nil, nil, fmt.Errorf("error decoding image: %w", err)
		}

		// ✅ Save WebP file
		uuidImgStr := uuid.New().String()[:16]
		webpFileName := fmt.Sprintf("%s.webp", uuidImgStr)
		webpPath := filepath.Join(uploadDir, webpFileName)

		webpFile, err := os.Create(webpPath)
		if err != nil {
			return nil, nil, fmt.Errorf("error creating WebP file: %w", err)
		}
		if err := webp.Encode(webpFile, img, &webp.Options{Quality: constants.WebpQuality}); err != nil {
			webpFile.Close()
			return nil, nil, fmt.Errorf("error encoding image to WebP: %w", err)
		}
		webpFile.Close()

		webpPaths = append(webpPaths, filepath.Join("/", folder, webpFileName))
	}

	return webpPaths, originalPaths, nil
}
