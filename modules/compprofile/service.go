package compprofile

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetProfile(ctx context.Context) (*CompanyProfile, error) {
	profile, err := s.repo.GetProfile(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Return empty profile
			return &CompanyProfile{
				Name:           "My Company",
				PrimaryColor:   "#3b82f6",
				SecondaryColor: "#1e40af",
			}, nil
		}
		return nil, err
	}
	return profile, nil
}

func (s *Service) SaveProfile(ctx context.Context, profile *CompanyProfile) error {
	return s.repo.UpsertProfile(ctx, profile)
}
