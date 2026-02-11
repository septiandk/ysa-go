package compprofile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// GetProfile returns the company profile (there is always one)
func (r *Repository) GetProfile(ctx context.Context) (*CompanyProfile, error) {
	profile := &CompanyProfile{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, description, address, phone, email, website, logo_url, primary_color, secondary_color, created_at, updated_at
		 FROM company_profiles LIMIT 1`,
	).Scan(
		&profile.ID, &profile.Name, &profile.Description, &profile.Address,
		&profile.Phone, &profile.Email, &profile.Website, &profile.LogoURL,
		&profile.PrimaryColor, &profile.SecondaryColor, &profile.CreatedAt, &profile.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return profile, nil
}

// UpsertProfile creates or updates the company profile
func (r *Repository) UpsertProfile(ctx context.Context, p *CompanyProfile) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO company_profiles (id, name, description, address, phone, email, website, logo_url, primary_color, secondary_color, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW(), NOW())
		 ON CONFLICT (id) DO UPDATE SET
		   name = $2, description = $3, address = $4, phone = $5, email = $6,
		   website = $7, logo_url = $8, primary_color = $9, secondary_color = $10, updated_at = NOW()`,
		p.ID, p.Name, p.Description, p.Address, p.Phone, p.Email, p.Website, p.LogoURL, p.PrimaryColor, p.SecondaryColor,
	)
	return err
}
