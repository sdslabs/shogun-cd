package store

import (
	"context"
	"errors"

	"github.com/kunalvirwal/shogun-cd/internal/config"
	"gorm.io/gorm"
)

type Store struct {
	db       *gorm.DB
	Cron     CronStore
	User     UserStore
	Webhook  WebhookStore
	Secret   SecretStore
	Pipeline PipelineStore
}

var (
	ErrRecordNotFound = errors.New("Record Not Found")
)

func NewStore(cfg *config.Config, db *gorm.DB) *Store {
	return &Store{
		db:       db,
		Cron:     newCronStore(db),
		User:     newUserStore(db),
		Webhook:  newWebhookStore(db),
		Secret:   newSecretStore(db),
		Pipeline: newPipelineStore(db),
	}
}

// Ping checks connectivity using the same SQL connection pool as application queries.
func (s *Store) Ping(ctx context.Context) error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}
