package repo

import (
	"core-api/internal/model"
	"fmt"
	"gorm.io/gorm"
)

type MenuRepo struct {
	db *gorm.DB
}

func NewMenuRepo(db *gorm.DB) *MenuRepo {
	return &MenuRepo{db: db}
}

func (r *MenuRepo) List() ([]*model.Menu, error) {
	var menus []*model.Menu
	err := r.db.Order("level desc, index asc, id asc").Find(&menus).Error
	return menus, err
}

func (r *MenuRepo) Access(userID int) ([]*model.Menu, error) {
	var menus []*model.Menu
	err := r.db.Where("status = ?", model.StatusActive).Order("level desc, index asc, id asc").Find(&menus).Error
	return menus, err
}

func (r *MenuRepo) Create(menu *model.Menu) error {
	return r.db.Create(menu).Error
}

func (r *MenuRepo) Save(menu *model.Menu) error {
	return r.db.Save(menu).Error
}

func (r *MenuRepo) Delete(id int) error {
	return r.db.Where("id = ?", id).Delete(&model.Menu{}).Error
}

func (r *MenuRepo) Sort(id int, menu *model.Menu) error {
	fmt.Println(id, menu)
	return r.db.Model(&model.Menu{}).Select("father", "index", "level").Where("id = ?", id).Updates(menu).Error
}

func (r *MenuRepo) GetActiveMenus() ([]model.Menu, error) {
	var menus []model.Menu
	err := r.db.Where("status = ?", model.StatusActive).Find(&menus).Error
	return menus, err
}
