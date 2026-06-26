package utilities

import (
	"blok/pkg/constants"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// Rugsat berlen faýl giňeltmeleri (kiçi harpda)
var allowedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".bmp":  true,
	".gif":  true,
	".webp": true,
	".mp4":  true,
	".mkv":  true,
	".webm": true,
}

// Rugsat berlen MIME tipleri (ilkinji 512 baýtdan kesgitlenýär)
var allowedMimeTypes = map[string]bool{
	"image/jpeg":       true,
	"image/png":        true,
	"image/bmp":        true,
	"image/gif":        true,
	"image/webp":       true,
	"video/mp4":        true,
	"video/x-matroska": true,
	"video/webm":       true,
}

// SafeSaveFile faýly howpsuz ýagdaýda saklaýar we onuň umumy URL-i yzyna gaýtarýar.
// folder – "profiles", "photos", "videos" ýaly bukja ady (uploads/ içinde).
// Gaýtarýan URL mysaly: "/profiles/abc123.jpg"
func SafeSaveFile(file *multipart.FileHeader, folder string) (string, error) {
	// 1. Göwrüm barlagy
	if file.Size > constants.MaxFileSize {
		return "", fmt.Errorf("faýl göwrümi rugsat edilenden uly (%d MB)", constants.MaxFileSize/(1024*1024))
	}

	// 2. Giňeldilme barlagy
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedExtensions[ext] {
		return "", fmt.Errorf("rugsat berilmedik faýl görnüşi: %s", ext)
	}

	// 3. MIME tipini barlamak üçin faýly aç (ilkinji 512 baýt okaýarys)
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("faýly açyp bolmady: %w", err)
	}
	defer src.Close()

	buf := make([]byte, 512)
	n, err := io.ReadFull(src, buf)
	// io.ErrUnexpectedEOF adaty ýagdaý – faýl 512 baýtdan kiçi bolanda ýüze çykýar.
	if err != nil && err != io.ErrUnexpectedEOF {
		return "", fmt.Errorf("faýly okap bolmady: %w", err)
	}
	mimeType := http.DetectContentType(buf[:n])
	if !allowedMimeTypes[mimeType] {
		return "", fmt.Errorf("rugsat berilmedik MIME tipi: %s", mimeType)
	}

	// 4. Maksatly bukjany döret
	dir := filepath.Join(".", "uploads", folder)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("bukja döredip bolmady: %w", err)
	}

	// 5. Täze unikal at döret (diňe UUID + giňeldilme)
	newName := uuid.New().String() + ext
	savePath := filepath.Join(dir, newName)

	// 6. Ýol manipulýasiýasynyň öňüni al
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	absSave, err := filepath.Abs(savePath)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(absSave, absDir) {
		return "", fmt.Errorf("ýol manipulýasiýasy ýüze çykaryldy")
	}

	// 7. Faýly täzeden aç we doly göçürip ýaz
	// (öňki Open()-dan soň pozisiýa nol däl, şonuň üçin ýene bir gezek Open() çagyrmaly)
	src2, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src2.Close()

	out, err := os.Create(savePath)
	if err != nil {
		return "", err
	}
	defer out.Close()

	if _, err := io.Copy(out, src2); err != nil {
		return "", fmt.Errorf("faýly ýazyp bolmady: %w", err)
	}

	// 8. URL-i yzyna gaýtar (öňünden "/" bilen)
	return "/" + folder + "/" + newName, nil
}
