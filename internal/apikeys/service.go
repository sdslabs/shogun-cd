package apikeys

import (
	"context"
	"crypto/rand"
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
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`
}

const (
	prefix     = "shg_"
	KeyEntropy = 32
)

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

func (s *Service) Authenticate(ctx context.Context, rawKey string) (*APIKey, error) {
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
		CreatedAt: key.CreatedAt,
		UpdatedAt: key.UpdatedAt,
	}
	return ak, nil
}

func (s *Service) Create(ctx context.Context, input *CreateParams) (string, error) {
	temp, err := generateSecretHex(KeyEntropy)
	if err != nil {
		return "", err
	}
	key := prefix + temp
	hash := keyHash(key)

	dbKey := &models.APIKey{
		Alias:     input.Alias,
		KeyHash:   hash,
		CreatedBy: input.CreatedBy,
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

func (s *Service) Delete(ctx context.Context, createdBy string, alias string) error {
	err := s.store.Delete(ctx, createdBy, alias)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrRecordNotFound):
			return ErrKeyNotFound
		default:
			return err
		}
	}
	return nil
}

func generateSecretHex(numByte int) (string, error) {
	bytes := make([]byte, numByte)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func keyHash(s string) string {
	h := sha256.New()
	h.Write([]byte(s))
	hash := h.Sum(nil)
	return hex.EncodeToString(hash)
}

func (s *Service) List(ctx context.Context, createdBy string) ([]*APIKey, error) {
	dbKeys, err := s.store.List(ctx, createdBy)
	if err != nil {
		return nil, err
	}
	results := make([]*APIKey, 0, len(dbKeys))
	for _, dbKey := range dbKeys {
		ak := &APIKey{
			ID:        dbKey.ID,
			Alias:     dbKey.Alias,
			CreatedBy: createdBy,
			CreatedAt: dbKey.CreatedAt,
			UpdatedAt: dbKey.UpdatedAt,
		}
		results = append(results, ak)

	}
	return results, nil
}
