package upload

import (
    "fmt"
    "io"
    "image"
    _ "image/jpeg"
    _ "image/png"
    "mime/multipart"
    "os"
    "path/filepath"
    "strings"
    "github.com/North-Pixels-Labs/quick-bite/internal/config"
    "github.com/google/uuid"
)

type UploadService struct {
    cfg *config.Config
}

func NewUploadService(cfg *config.Config) *UploadService {
    return &UploadService{cfg: cfg}
}

func (s *UploadService) SaveImage(file *multipart.FileHeader) (string, error) {
    if file.Size > s.cfg.Upload.MaxSize {
        return "", fmt.Errorf("file too large")
    }
    ext := strings.ToLower(filepath.Ext(file.Filename))
    switch ext {
    case ".jpg", ".jpeg", ".png":
    default:
        return "", fmt.Errorf("unsupported file type")
    }
    if err := os.MkdirAll(s.cfg.Upload.Path, 0755); err != nil {
        return "", err
    }
    name := uuid.New().String() + ext
    dst := filepath.Join(s.cfg.Upload.Path, name)
    // Dimension check (min 200x200)
    if err := checkDimensions(file, 200, 200); err != nil {
        return "", err
    }
    if err := saveUploadedFile(file, dst); err != nil {
        return "", err
    }
    return "/uploads/" + name, nil
}

func (s *UploadService) SaveDocument(file *multipart.FileHeader) (string, error) {
    if file.Size > s.cfg.Upload.MaxSize {
        return "", fmt.Errorf("file too large")
    }
    ext := strings.ToLower(filepath.Ext(file.Filename))
    switch ext {
    case ".jpg", ".jpeg", ".png", ".pdf":
    default:
        return "", fmt.Errorf("unsupported file type")
    }
    if err := os.MkdirAll(s.cfg.Upload.Path, 0755); err != nil {
        return "", err
    }
    name := uuid.New().String() + ext
    dst := filepath.Join(s.cfg.Upload.Path, name)
    if err := saveUploadedFile(file, dst); err != nil {
        return "", err
    }
    return "/uploads/" + name, nil
}

func saveUploadedFile(fh *multipart.FileHeader, dst string) error {
    src, err := fh.Open()
    if err != nil { return err }
    defer src.Close()
    out, err := os.Create(dst)
    if err != nil { return err }
    defer out.Close()
    if _, err := io.Copy(out, src); err != nil { return err }
    return nil
}

func checkDimensions(fh *multipart.FileHeader, minW, minH int) error {
    src, err := fh.Open()
    if err != nil { return err }
    defer src.Close()
    // Re-open based on type
    // image.Decode supports jpeg and png
    // To avoid registering formats, rely on automatic detection
    img, _, err := image.Decode(src)
    if err != nil { return fmt.Errorf("invalid image") }
    b := img.Bounds()
    w, h := b.Dx(), b.Dy()
    if w < minW || h < minH {
        return fmt.Errorf("image too small")
    }
    return nil
}
