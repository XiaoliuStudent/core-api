package model

type UserPassword struct {
	Model
	UserID uint   `gorm:"uniqueIndex" json:"user_id"`
	Hash   string `gorm:"comment:密码HASH MD5" json:"hash"`
}

func (m UserPassword) TableName() string {
	return "password"
}
