package domain

type Habit struct {
	ID          uint     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string   `json:"name" gorm:"not null"`
	Description string   `json:"description"`
	CategoryID  uint     `json:"category_id" gorm:"not null"`
	Category    Category `json:"-" gorm:"foreignKey:CategoryID"`
}
