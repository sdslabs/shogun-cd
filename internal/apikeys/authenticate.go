package apikeys

import (
	"context"
	"errors"
	"strings"

	"github.com/kunalvirwal/shogun-cd/internal/store"
)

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
