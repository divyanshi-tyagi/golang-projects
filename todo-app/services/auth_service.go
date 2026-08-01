/*REGISTER-----               LOGIN-------

Receive User                Email + Password
      │                             │
      ▼                             ▼
Check Email Exists              Find User
      │                             │
      ▼                             ▼
Hash Password                Compare Password
      │                             │
      ▼                             ▼
Save User                     Generate JWT
      │                             │
      ▼                             ▼
Return Success                Return Token
*/

package services

import (
	"fmt"
	"todo-app/config"
	"todo-app/models"
	"todo-app/repository"
	"todo-app/utils"

	"gorm.io/gorm"
)

// Register a new user
func RegisterUser(db *gorm.DB, user *models.User) error {
	//checks if email already exist
	existingUser, err := repository.GetUserByEmail(db, user.Email)
	if err != nil {
		return err
	}
	if existingUser != nil {
		return fmt.Errorf("email already registered")
	}

	//Hash password
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword

	//Default role
	if user.Role == "" {
		user.Role = "user"
	}

	//save user
	return repository.CreateUser(db, user)
}

// LOGIN RESPONSE
type LoginResponse struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

func LoginUser(
	db *gorm.DB,
	cfg *config.Config,
	email string,
	password string,
) (*LoginResponse, error) {
	user, err := repository.GetUserByEmail(db, email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	//compare password
	err = utils.CheckPassword(password, user.Password)
	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	//generate JWT
	token, err := utils.GenerateToken(
		uint(user.ID),
		user.Email,
		user.Role,
		cfg.JWT.Secret,
		cfg.JWT.ExpireHours,
	)
	if err != nil {
		return nil, err
	}
	return &LoginResponse{
		Token: token,
		User:  user,
	}, nil
}
