package store

import (
	"context"
	"errors"

	"github.com/kunalvirwal/shogun-cd/internal/models"
	"gorm.io/gorm"
)

type APIKeyStore interface {
	Create(ctx context.Context, in *models.APIKey) error
	List(ctx context.Context, createdBy string) ([]*models.APIKey, error)
	FindByHash(ctx context.Context, hash string) (*models.APIKey, error)
	Delete(ctx context.Context, createdBy string, alias string) error
}

type apiKeyStore struct {
	db *gorm.DB
}

func newAPIKeyStore(db *gorm.DB) *apiKeyStore {
	return &apiKeyStore{
		db: db,
	}
}

var (
	ErrAliasCollision = errors.New("Alias Collision")
)

func (a *apiKeyStore) Create(ctx context.Context, in *models.APIKey) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err := gorm.G[models.APIKey](a.db).
		Create(ctx, in); err != nil {
		switch {
		case errors.Is(err, gorm.ErrDuplicatedKey):
			return ErrAliasCollision

		default:
			return err
		}
	}

	return nil
}

func (a *apiKeyStore) List(ctx context.Context, createdBy string) ([]*models.APIKey, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	keys, err := gorm.G[*models.APIKey](a.db).
		Where(&models.APIKey{CreatedBy: createdBy}).
		Find(ctx)
	if err != nil {
		return nil, err
	}
	return keys, nil
}

func (a *apiKeyStore) FindByHash(ctx context.Context, hash string) (*models.APIKey, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	key, err := gorm.G[*models.APIKey](a.db).
		Where(&models.APIKey{KeyHash: hash}).
		First(ctx)
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}
	return key, nil
}

func (a *apiKeyStore) Delete(ctx context.Context, createdBy string, alias string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	rows, err := gorm.G[models.APIKey](a.db).
		Where(&models.APIKey{CreatedBy: createdBy, Alias: alias}).
		Delete(ctx)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrRecordNotFound
	}
	return nil
}
