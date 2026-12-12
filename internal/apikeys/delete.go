package apikeys

import (
	"context"
	"errors"

	"github.com/kunalvirwal/shogun-cd/internal/store"
)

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
