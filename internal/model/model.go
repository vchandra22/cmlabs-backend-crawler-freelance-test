package model

import "time"

type CrawlRequest struct {
	URL string `json:"url" binding:"required" example:"https://cmlabs.co"`
}

type BatchCrawlRequest struct {
	URLs []string `json:"urls" binding:"required,min=1" example:"https://cmlabs.co,https://sequence.day"`
}

type CrawlResponse struct {
	URL             string `json:"url" example:"https://cmlabs.co"`
	Mode            string `json:"mode" example:"browser-rendered"`
	SavedPath       string `json:"saved_path" example:"output/cmlabs.co/latest.html"`
	Title           string `json:"title" example:"Professional and Reliable SEO Agency Indonesia - cmlabs"`
	RenderingType   string `json:"rendering_type" example:"SSR"`
	RequiresJS      bool   `json:"requires_js" example:"false"`
	IsPWA           bool   `json:"is_pwa" example:"true"`
	CrawlerStrategy string `json:"crawler_strategy" example:"STATIC_HTTP"`
}

type BatchCrawlResponse struct {
	Results []CrawlResponse `json:"results"`
}

type Metadata struct {
	URL             string    `json:"url"`
	Domain          string    `json:"domain"`
	Mode            string    `json:"mode"`
	Title           string    `json:"title"`
	SavedPath       string    `json:"saved_path"`
	CrawledAt       time.Time `json:"crawled_at"`
	RenderingType   string    `json:"rendering_type"`
	RequiresJS      bool      `json:"requires_js"`
	IsPWA           bool      `json:"is_pwa"`
	CrawlerStrategy string    `json:"crawler_strategy"`
}

type APIResponse struct {
	Success bool        `json:"success" example:"true"`
	Message string      `json:"message" example:"Crawl berhasil"`
	Data    interface{} `json:"data,omitempty"`
}

type ResultListResponse struct {
	Results []Metadata `json:"results"`
}
