package apikeys

import (
	"context"
)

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
