package model

import (
	"encoding/json"
	"time"
)

type Slice[T any] []T

func (s Slice[T]) MarshalJSON() ([]byte, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]T(s))
}

type Model struct {
	ID        uint      `gorm:"PrimaryKey;AutoIncrement;comment:ID" json:"id"`
	CreatedAt time.Time `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"update_at"`
	DeletedAt time.Time `gorm:"comment:删除时间" json:"delete_at"`
}
