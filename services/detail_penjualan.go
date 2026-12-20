package services

import (
	"context"

	"pos_material/repositories"
)

type DetailPenjualanResponse struct {
	Items   []repositories.DetailPenjualanRow     `json:"items"`
	Summary *repositories.DetailPenjualanSummary `json:"summary"`
}

type DetailPenjualanService interface {
	GetAll(ctx context.Context, filter repositories.DetailPenjualanFilter) (*DetailPenjualanResponse, error)
	GetByID(ctx context.Context, id int) (*repositories.DetailPenjualanRow, error)
	Delete(ctx context.Context, id int) error
}

type detailPenjualanService struct {
	repo repositories.DetailPenjualanRepository
}

func NewDetailPenjualanService(repo repositories.DetailPenjualanRepository) DetailPenjualanService {
	return &detailPenjualanService{repo: repo}
}

func (s *detailPenjualanService) GetAll(ctx context.Context, filter repositories.DetailPenjualanFilter) (*DetailPenjualanResponse, error) {
	items, err := s.repo.GetAll(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []repositories.DetailPenjualanRow{}
	}

	summary, err := s.repo.GetSummary(ctx, filter)
	if err != nil {
		return nil, err
	}

	return &DetailPenjualanResponse{
		Items:   items,
		Summary: summary,
	}, nil
}

func (s *detailPenjualanService) GetByID(ctx context.Context, id int) (*repositories.DetailPenjualanRow, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *detailPenjualanService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}