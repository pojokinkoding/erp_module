package repository

import (
	"database/sql"
	"erp-ku/lib"
	"erp-ku/model"
	"time"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (ur *UserRepository) GetUserByUsername(username string) (model.User, error) {
	var user model.User
	// check user
	res := ur.db.Raw(`
	SELECT 
		id,
		username,
		password,
		full_name,
		last_login,
		is_active
	FROM users 
	WHERE username = @username 
	AND is_active = true`,
		sql.Named("username", username)).Take(&user)
	if res.Error != nil {
		return user, res.Error
	}

	return user, nil
}

func (r *UserRepository) GetUserByID(id int) (model.User, error) {
	var user model.User
	res := r.db.Raw(`
        SELECT 
            id,
            username,
            password,
            email,
            full_name,
            is_active,
            last_login,
            created_at,
            updated_at
        FROM users 
        WHERE id = @id 
        AND is_active = true`,
		sql.Named("id", id)).Take(&user)

	if res.Error != nil {
		return user, res.Error
	}

	return user, nil
}

func (r *UserRepository) CreateUser(username, password string, email, fullName *string) (model.User, error) {
	hashedPassword, err := lib.HashPassword(password)
	if err != nil {
		return model.User{}, err
	}

	now := time.Now()
	user := model.User{
		Username:  username,
		Password:  hashedPassword,
		Email:     email,
		FullName:  fullName,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Using raw SQL for consistency with other repository methods
	err = r.db.Exec(`
		INSERT INTO users (
			username, password, email, full_name, is_active, created_at, updated_at
		) VALUES (
			@username, @password, @email, @full_name, @is_active, @created_at, @updated_at
		) RETURNING id`,
		sql.Named("username", user.Username),
		sql.Named("password", user.Password),
		sql.Named("email", user.Email),
		sql.Named("full_name", user.FullName),
		sql.Named("is_active", user.IsActive),
		sql.Named("created_at", user.CreatedAt),
		sql.Named("updated_at", user.UpdatedAt),
	).Error

	if err != nil {
		return model.User{}, err
	}

	// Get the created user to return
	return r.GetUserByUsername(username)
}
