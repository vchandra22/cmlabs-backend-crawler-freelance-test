package utils

import (
	"net/url"
	"strings"
)

func NormalizeURL(rawURL string) (string, error) {
	// Tambahkan https:// jika tidak ada schema
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	// Parse URL untuk validasi dan normalisasi
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	// Hilangkan trailing slash dari path
	parsedURL.Path = strings.TrimSuffix(parsedURL.Path, "/")

	return parsedURL.String(), nil
}

// ExtractDomain mengambil domain dari URL untuk digunakan sebagai nama folder
func ExtractDomain(rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	// Ambil hostname dari URL
	domain := parsedURL.Hostname()

	// Hapus www. prefix jika ada untuk konsistensi
	domain = strings.TrimPrefix(domain, "www.")

	return domain, nil
}

func SanitizePath(path string) string {
	// Replace karakter yang tidak aman dengan karakter aman
	replacer := strings.NewReplacer(
		":", "-",
		"/", "-",
		"\\", "-",
		"?", "",
		"&", "",
		"=", "",
		" ", "_",
	)
	return replacer.Replace(path)
}
