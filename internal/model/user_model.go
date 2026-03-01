package model

type UserState int

const (
	UserStateDisabled UserState = 0
	UserStateActive   UserState = 1
	UserStateDeleted  UserState = 2
)

type User struct {
	Model
	ID       int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Username string    `gorm:"size:64,uniqueIndex;comment:用户名" json:"username"`
	Nickname string    `gorm:"size:64;comment:用户昵称" json:"nickname"`
	Phone    string    `gorm:"size:11:comment:用户电话" json:"phone"`
	Email    string    `gorm:"size:128:comment:用户邮箱" json:"email"`
	Status   UserState `gorm:"default=0;comment:用户状态" json:"status"`
}

func (u *User) TableName() string {
	return "user"
}
