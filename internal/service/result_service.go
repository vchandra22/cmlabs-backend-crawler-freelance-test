package service

import (
	"crawler-website/internal/model"
	"crawler-website/internal/repository"
)

type ResultService interface {
	ListResults() ([]model.Metadata, error)
	GetResult(domain string) (*model.Metadata, error)
}

type ResultServiceImpl struct {
	metadataRepo repository.MetadataRepository
}

func NewResultService(metadataRepo repository.MetadataRepository) *ResultServiceImpl {
	return &ResultServiceImpl{
		metadataRepo: metadataRepo,
	}
}

func (s *ResultServiceImpl) ListResults() ([]model.Metadata, error) {
	return s.metadataRepo.List()
}

func (s *ResultServiceImpl) GetResult(domain string) (*model.Metadata, error) {
	return s.metadataRepo.GetByDomain(domain)
}
