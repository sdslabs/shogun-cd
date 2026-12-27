package apikeys

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/kunalvirwal/shogun-cd/internal/models"
	"github.com/kunalvirwal/shogun-cd/internal/store"
	"github.com/kunalvirwal/shogun-cd/internal/utils"
)

type APIKeyService interface {
	Create(ctx context.Context, input *CreateParams) (string, error)
	List(ctx context.Context, owner string) ([]*APIKey, error)
	Delete(ctx context.Context, owner string, alias string) error
	Authenticate(ctx context.Context, rawKey string) (*APIKey, error)
}

var (
	ErrAliasCollision = errors.New("Alias Already Exists")
	ErrAuthFailed     = errors.New("API Key Authentication Failed")
)

type APIKey struct {
	ID        string    `json:"-"`
	Alias     string    `json:"alias"`
	CreatedBy string    `json:"created_by"`
	Owner     string    `json:"owner"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`
}

const (
	prefix     = "shogun_"
	KeyEntropy = 32 //32 bytes, 256 bits
)

type service struct {
	store  store.APIKeyStore
	logger utils.Logger
}

func NewAPIKeyService(l utils.Logger, s *store.Store) APIKeyService {
	svc := &service{
		store:  s.APIKey,
		logger: l,
	}
	return svc
}

func (s *service) Authenticate(ctx context.Context, rawKey string) (*APIKey, error) {
	if !strings.HasPrefix(rawKey, prefix) {
		return nil, ErrAuthFailed
	}

	hash := keyHash(rawKey)
	key, err := s.store.FindByHash(ctx, hash)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrRecordNotFound):
			return nil, ErrAuthFailed
		default:
			return nil, err
		}
	}
	ak := &APIKey{
		ID:        key.ID,
		Alias:     key.Alias,
		CreatedBy: key.CreatedBy,
		Owner:     key.Owner,
		CreatedAt: key.CreatedAt,
		UpdatedAt: key.UpdatedAt,
	}
	return ak, nil
}

func (s *service) Create(ctx context.Context, input *CreateParams) (string, error) {
	temp, err := utils.GenerateSecretHex(KeyEntropy)
	if err != nil {
		return "", err
	}
	key := prefix + temp
	hash := keyHash(key)

	dbKey := &models.APIKey{
		Alias:     input.Alias,
		KeyHash:   hash,
		CreatedBy: input.CreatedBy,
		Owner:     input.Owner,
	}
	if err := s.store.Create(ctx, dbKey); err != nil {
		switch {
		case errors.Is(err, store.ErrAliasCollision):
			return "", ErrAliasCollision
		default:
			return "", err
		}
	}
	return key, nil

}

func (s *service) Delete(ctx context.Context, owner string, alias string) error {
	if err := s.store.Delete(ctx, owner, alias); err != nil {
		return err
	}
	return nil
}

func keyHash(s string) string {
	h := sha256.New()
	h.Write([]byte(s))
	hash := h.Sum(nil)
	return hex.EncodeToString(hash)
}

func (s *service) List(ctx context.Context, owner string) ([]*APIKey, error) {
	dbKeys, err := s.store.List(ctx, owner)
	if err != nil {
		return nil, err
	}
	results := make([]*APIKey, 0, len(dbKeys))
	for _, dbKey := range dbKeys {
		ak := &APIKey{
			ID:        dbKey.ID,
			Alias:     dbKey.Alias,
			CreatedBy: dbKey.CreatedBy,
			Owner:     dbKey.Owner,
			CreatedAt: dbKey.CreatedAt,
			UpdatedAt: dbKey.UpdatedAt,
		}
		results = append(results, ak)

	}
	return results, nil
}
