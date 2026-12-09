package apikeys

import (
	"context"
	"errors"
	"time"

	"github.com/kunalvirwal/shogun-cd/internal/store"
	"github.com/kunalvirwal/shogun-cd/internal/utils"
)

type APIKeyService interface {
	Create(ctx context.Context, input *CreateParams) (string, error)
	List(ctx context.Context, createdBy string) ([]*APIKey, error)
	Delete(ctx context.Context, createdBy string, alias string) error
	Authenticate(ctx context.Context, rawKey string) (*APIKey, error)
}

var (
	ErrAliasCollision = errors.New("Alias Already Exists")
	ErrAuthFailed     = errors.New("API Key Authentication Failed")
	ErrKeyNotFound    = errors.New("Key Does Not Exist")
)

type APIKey struct {
	ID        string    `json:"-"`
	Alias     string    `json:"alias"`
	KeyHash   string    `json:"-"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`
}

type Service struct {
	store  store.APIKeyStore
	logger utils.Logger
}

func NewAPIKeyService(l utils.Logger, s *store.Store) APIKeyService {
	svc := &Service{
		store:  s.APIKey,
		logger: l,
	}
	return svc
}
