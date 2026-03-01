package context

import (
	"core-api/internal/config"
	"gorm.io/gorm"
)

type AppContext struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func NewContext(cfg *config.Config, db *gorm.DB) *AppContext {
	return &AppContext{DB: db, Cfg: cfg}
}
