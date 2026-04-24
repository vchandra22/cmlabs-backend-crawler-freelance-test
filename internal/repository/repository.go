package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"crawler-website/internal/model"
)

// HTMLRepository interface untuk penyimpanan HTML
type HTMLRepository interface {
	Save(domain, html string) (string, error)
	SaveWithTimestamp(domain, html string) (string, error)
}

// FileHTMLRepository implementasi HTMLRepository untuk filesystem
type FileHTMLRepository struct {
	baseDir string
}

// NewFileHTMLRepository membuat instance FileHTMLRepository baru
func NewFileHTMLRepository(baseDir string) *FileHTMLRepository {
	return &FileHTMLRepository{
		baseDir: baseDir,
	}
}

// Save menyimpan HTML ke file latest.html
func (r *FileHTMLRepository) Save(domain, html string) (string, error) {
	// Buat direktori untuk domain jika belum ada
	domainDir := filepath.Join(r.baseDir, domain)
	if err := os.MkdirAll(domainDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori: %w", err)
	}

	// Simpan ke file latest.html
	filePath := filepath.Join(domainDir, "latest.html")
	if err := os.WriteFile(filePath, []byte(html), 0644); err != nil {
		return "", fmt.Errorf("gagal menyimpan file HTML: %w", err)
	}

	return filePath, nil
}

// SaveWithTimestamp menyimpan HTML ke file dengan nama bertimestamp
func (r *FileHTMLRepository) SaveWithTimestamp(domain, html string) (string, error) {
	// Buat direktori untuk domain jika belum ada
	domainDir := filepath.Join(r.baseDir, domain)
	if err := os.MkdirAll(domainDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori: %w", err)
	}

	// Generate nama file dengan timestamp
	timestamp := time.Now().Format("2006-01-02T15-04-05")
	filePath := filepath.Join(domainDir, timestamp+".html")
	if err := os.WriteFile(filePath, []byte(html), 0644); err != nil {
		return "", fmt.Errorf("gagal menyimpan file HTML: %w", err)
	}

	return filePath, nil
}

// MetadataRepository interface untuk penyimpanan metadata
type MetadataRepository interface {
	Save(metadata *model.Metadata) error
	GetByDomain(domain string) (*model.Metadata, error)
	List() ([]model.Metadata, error)
}

// FileMetadataRepository implementasi MetadataRepository untuk filesystem
type FileMetadataRepository struct {
	baseDir string
}

// NewFileMetadataRepository membuat instance FileMetadataRepository baru
func NewFileMetadataRepository(baseDir string) *FileMetadataRepository {
	return &FileMetadataRepository{
		baseDir: baseDir,
	}
}

// Save menyimpan metadata ke file JSON
func (r *FileMetadataRepository) Save(metadata *model.Metadata) error {
	// Buat direktori untuk domain jika belum ada
	domainDir := filepath.Join(r.baseDir, metadata.Domain)
	if err := os.MkdirAll(domainDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat direktori: %w", err)
	}

	// Serialize metadata ke JSON dengan format indented
	filePath := filepath.Join(domainDir, "metadata.json")
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return fmt.Errorf("gagal marshal metadata: %w", err)
	}

	// Simpan ke file
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("gagal menyimpan metadata: %w", err)
	}

	return nil
}

// GetByDomain mengambil metadata berdasarkan nama domain
func (r *FileMetadataRepository) GetByDomain(domain string) (*model.Metadata, error) {
	// Baca file metadata.json
	filePath := filepath.Join(r.baseDir, domain, "metadata.json")
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca metadata: %w", err)
	}

	// Deserialize JSON ke struct
	var metadata model.Metadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("gagal unmarshal metadata: %w", err)
	}

	return &metadata, nil
}

// List mengambil semua metadata yang tersimpan
func (r *FileMetadataRepository) List() ([]model.Metadata, error) {
	// Baca semua direktori di base directory
	entries, err := os.ReadDir(r.baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Metadata{}, nil
		}
		return nil, fmt.Errorf("gagal membaca direktori: %w", err)
	}

	// Kumpulkan metadata dari setiap domain
	var results []model.Metadata
	for _, entry := range entries {
		if !entry.IsDir() {
			continue // skip file, hanya proses direktori
		}

		// Ambil metadata untuk domain ini
		metadata, err := r.GetByDomain(entry.Name())
		if err != nil {
			continue // skip jika metadata tidak ada atau error
		}
		results = append(results, *metadata)
	}

	return results, nil
}
