package utilities

import (
	"github.com/disintegration/imaging"
)

func ResizeImage(inputPath, outputPath string, width, height int) error {
	src, err := imaging.Open(inputPath)
	if err != nil {
		return err
	}

	dst := imaging.Resize(src, width, height, imaging.Lanczos)

	return imaging.Save(dst, outputPath)
}

func CreateThumbnail(inputPath, outputPath string) error {
	return ResizeImage(inputPath, outputPath, 320, 180)
}
