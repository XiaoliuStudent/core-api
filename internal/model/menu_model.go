package model

const (
	StatusDisabled int = 0
	StatusActive   int = 1
	StatusDeleted  int = 2
)

type Menu struct {
	Model
	ID     int          `gorm:"primary_key;AUTO_INCREMENT;comment:菜单ID" json:"id"`
	Index  int          `gorm:"AutoIncrement;comment:排序，越小优先级越高" json:"index"`
	Father int          `gorm:"default=0;comment:父菜单ID" json:"father"`
	Level  int          `gorm:"default=0;comment:菜单等级;not null" json:"level"`
	Name   string       `gorm:"size:128;not null;comment:名称" json:"name"`
	Icon   string       `gorm:"size:128;default='';comment:图标" json:"icon"`
	Type   int          `gorm:"size:255;default='path';comment:类型" json:"type"`
	Path   string       `gorm:"size:255;default='';comment:路由" json:"path"`
	Menus  Slice[*Menu] `gorm:"-" json:"menus"`
	Status int          `gorm:"type:int;default:1;comment:状态 0=禁用, 1=启用" json:"status" binding:"oneof=0 1"`
}

func (m *Menu) TableName() string {
	return "menu"
}
