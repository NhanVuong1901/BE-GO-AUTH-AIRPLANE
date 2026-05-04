package models

import "time"

type User struct {
	ID       int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name     string `json:"name" gorm:"type:varchar(120);not null"`
	Email    string `json:"email" gorm:"type:varchar(180);uniqueIndex;not null"`
	Password string `json:"-" gorm:"type:varchar(255);not null"`

	Phone     string    `json:"phone,omitempty" gorm:"type:varchar(30)"`
	AvatarURL string    `json:"avatar_url,omitempty" gorm:"type:varchar(500)"`
	Role      string    `json:"role" gorm:"type:varchar(30);not null;default:'user'"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
