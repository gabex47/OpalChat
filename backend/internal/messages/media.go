package messages

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LocalMediaStore struct {
	dir        string
	publicURL string
}

type UploadResult struct {
	URL  string `json:"url"`
	Type string `json:"type"`
}

func NewLocalMediaStore(dir, publicURL string) *LocalMediaStore {
	return &LocalMediaStore{
		dir:        dir,
		publicURL: strings.TrimRight(publicURL, "/"),
	}
}

func (s *LocalMediaStore) SaveImage(c *gin.Context) (UploadResult, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 12<<20)

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		return UploadResult{}, errors.New("image file is required")
	}
	defer file.Close()

	buffer := make([]byte, 512)
	n, _ := file.Read(buffer)
	contentType := http.DetectContentType(buffer[:n])
	if !strings.HasPrefix(contentType, "image/") {
		return UploadResult{}, errors.New("only image uploads are supported")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return UploadResult{}, err
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext == "" {
		ext = extensionForImage(contentType)
	}
	if ext == "" {
		ext = ".jpg"
	}

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return UploadResult{}, err
	}

	filename := uuid.NewString() + ext
	targetPath := filepath.Join(s.dir, filename)
	target, err := os.Create(targetPath)
	if err != nil {
		return UploadResult{}, err
	}
	defer target.Close()

	if _, err := io.Copy(target, file); err != nil {
		return UploadResult{}, err
	}

	return UploadResult{
		URL:  s.publicURL + "/" + filename,
		Type: "image",
	}, nil
}

func extensionForImage(contentType string) string {
	switch contentType {
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	default:
		return ".jpg"
	}
}
