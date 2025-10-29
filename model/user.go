// model/user.go
package model

import "time"

type User struct {
	Id        int        `json:"id" gorm:"primaryKey;column:id"`
	Username  string     `json:"username" gorm:"column:username"`
	Password  string     `json:"-" gorm:"column:password"`
	Email     *string    `json:"email,omitempty" gorm:"column:email"`
	FullName  *string    `json:"full_name,omitempty" gorm:"column:full_name"`
	IsActive  bool       `json:"is_active" gorm:"column:is_active"`
	LastLogin *time.Time `json:"last_login,omitempty" gorm:"column:last_login"`
	CreatedAt time.Time  `json:"created_at" gorm:"column:created_at"`
	UpdatedAt time.Time  `json:"updated_at" gorm:"column:updated_at"`
}
