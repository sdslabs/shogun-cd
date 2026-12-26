package models

import "time"

const (
	APIKeyTableName = "api_keys"

	APIKeyColID        = "id"
	APIKeyColAlias     = "alias"
	APIKeyColKeyHash   = "key_hash"
	APIKeyColCreatedBy = "created_by"
	APIKeyColOwner     = "owner"

	APIKeyColCreatedAt = "created_at"
	APIKeyColUpdatedAt = "updated_at"
)

type APIKey struct {
	ID        string    `gorm:"column:id; primaryKey; type:uuid; default:gen_random_uuid()"`
	Alias     string    `gorm:"column:alias; type:varchar(100); not null; uniqueIndex:idx_owner_alias"`
	KeyHash   string    `gorm:"column:key_hash; type:varchar(64); not null; uniqueIndex" json:"-"`
	CreatedBy string    `gorm:"column:created_by; type:varchar(100); not null"`
	Owner     string    `gorm:"column:owner; type:varchar(100); not null; uniqueIndex:idx_owner_alias"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (APIKey) TableName() string {
	return APIKeyTableName
}
