package apikeys

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/kunalvirwal/shogun-cd/internal/models"
	"github.com/kunalvirwal/shogun-cd/internal/store"
)

const (
	prefix     = "shg_"
	KeyEntropy = 32
)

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
