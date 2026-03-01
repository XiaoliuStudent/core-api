package register

import (
	"core-api/internal/context"
	"core-api/internal/model"
)

func Models(svc *context.AppContext) error {
	err := svc.DB.AutoMigrate(
		&model.User{},
		&model.Menu{},
		&model.UserPassword{},
	)
	if err != nil {
		return err
	}
	return nil
}
