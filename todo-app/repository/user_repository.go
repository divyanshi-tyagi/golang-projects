package repository
import ( 
	"fmt"
	"todo-app/models"
	"gorm.io/gorm"
	"errors"
)

//create user
func CreateUser(db *gorm.DB, user *models.User) error {
	
	if err:=db.Create(user).Error; err!=nil{
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

//get user by ID
func GetUserByID(db *gorm.DB, id int) (*models.User, error) {
	var user models.User

	err:=db.First(&user, id).Error
	if err!=nil {
		if errors.Is(err, gorm.ErrRecordNotFound){
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user: %w",err)
	}
	return &user,nil
}

//get user by email
func GetUserByEmail(db *gorm.DB, email string) (*models.User, error) {
	var user models.User
	err:= db.Where("email = ? ", email).First(&user).Error
	if err!=nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by email: %w",err)
	}
	return &user, nil
}

//get all users 
func GetAllUsers(db *gorm.DB) ([]models.User, error){
	var users []models.User
	err:=db.Find(&users).Error
	if err!=nil {
		return nil, fmt.Errorf("failed to get users: %w",err)
	}
	return users, nil
}

//update an existing user
func UpdateUser(db *gorm.DB, user *models.User) error {

	result := db.Model(&models.User{}).
		Where("id = ?", user.ID).
		Updates(map[string]interface{}{
			"name":     user.Name,
			"email":    user.Email,
			"password": user.Password,
			"role":     user.Role,
		})

	if result.Error != nil {
		return fmt.Errorf("failed to update user: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// DeleteUser deletes a user by ID.
func DeleteUser(db *gorm.DB, id int) error {

	result := db.Delete(&models.User{}, id)

	if result.Error != nil {
		return fmt.Errorf("failed to delete user: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}