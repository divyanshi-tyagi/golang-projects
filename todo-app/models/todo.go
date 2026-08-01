package models
import "time"
type Todo struct {
	ID int `gorm:"primaryKey" json:"id"`
	UserID int `gorm:"column:user_id" json:"user_id"`
	Title string `gorm:"column:title" json:"title"`
	Description string `gorm:"column:description" json:"description"`
	Completed bool `gorm:"column:completed" json:"completed"`
	DueDate *time.Time `gorm:"due_date" json:"due_date"` //due date is a pointer
	CreatedAt time.Time `gorm:"created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"updated_at" json:"updated_at"`
}
func (Todo) TableName() string{
	return "todos"
}