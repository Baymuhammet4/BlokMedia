package utilities

import (
	"blok/pkg/constants"
	"blok/pkg/errlst"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/chai2010/webp"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"golang.org/x/image/bmp"
)

type Format string

const (
	Png  Format = ".png"
	Jpg  Format = ".jpg"
	Jpeg Format = ".jpeg"
	Bmp  Format = ".bmp"
)

// saveUploadedFile for without dry code.
func saveUploadedFile(file *multipart.FileHeader, uploadDir, prefix string) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("opening file: %w", err)
	}
	defer src.Close()

	ext := filepath.Ext(file.Filename)
	uniqueName := fmt.Sprintf("%s-%s%s", prefix, uuid.New().String()[:16], ext)
	dstPath := filepath.Join(uploadDir, uniqueName)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", fmt.Errorf("error creating file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("copying file: %w", err)
	}

	return uniqueName, nil
}

func ReadImage(c *fiber.Ctx, field string, folder string) (*multipart.FileHeader, string, error) {
	// Source.
	file, err := c.FormFile(field)
	if err != nil {
		return nil, "", fmt.Errorf("utilities.ReadImage[c.FormFile]: %w", err)
	}

	// check file size.
	if file.Size > constants.MaxFileSize {
		return nil, "", errlst.ErrFileSizeExceedLimit
	}

	// uploadDir for uploads directory.
	uploadDir := filepath.Join(".", "uploads", folder)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, "", fmt.Errorf("utilities.ReadImage[os.MkdirAll]: %w", err)
	}

	prefix := uuid.New().String()[:6]
	uniqueName, err := saveUploadedFile(file, uploadDir, prefix)
	if err != nil {
		return nil, "", err
	}

	relativePath := filepath.Join("/", folder, uniqueName)

	return file, relativePath, nil
}

func SaveImage(c *fiber.Ctx, field string, folder string) (string, string, error) {
	file, originalFileName, err := ReadImage(c, field, folder)
	if err != nil {
		return "", "", err
	}

	uploadDir := filepath.Join(".", "uploads", folder)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", "", fmt.Errorf("error: creating directory in SaveImage: %w", err)
	}

	src, err := file.Open()
	if err != nil {
		return "", "", err
	}
	defer src.Close()

	var img image.Image
	switch strings.ToLower(filepath.Ext(file.Filename)) {
	case string(Jpg), string(Jpeg):
		img, err = jpeg.Decode(src)
	case string(Png):
		img, err = png.Decode(src)
	case string(Bmp):
		img, err = bmp.Decode(src)
	default:
		err = fmt.Errorf("unsupported image format: %s", filepath.Ext(file.Filename))
	}
	if err != nil {
		return "", "", fmt.Errorf("error decoding image: %w", err)
	}

	uuidImgStr := uuid.New().String()[:16]
	webpFileName := fmt.Sprintf("%s.webp", uuidImgStr)
	webpPath := filepath.Join(uploadDir, webpFileName)

	webpFile, err := os.Create(webpPath)
	if err != nil {
		return "", "", fmt.Errorf("error creating WebP file: %w", err)
	}
	defer webpFile.Close()

	// Encode the image to WebP format.
	if err := webp.Encode(webpFile, img, &webp.Options{Quality: constants.WebpQuality}); err != nil {
		return "", "", fmt.Errorf("error encoding image to WebP: %w", err)
	}

	return filepath.Join("/", folder, "/", webpFileName), originalFileName, nil
}
