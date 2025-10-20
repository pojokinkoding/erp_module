package model

// User model structure
type User struct {
	Id       int    `gorm:"column:clientuserid"`
	Username string `gorm:"column:clientuserusername"`
	Password string `gorm:"column:clientuserpassword"`
}
