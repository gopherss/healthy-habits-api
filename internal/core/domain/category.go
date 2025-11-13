package domain

type Category struct {
	ID     uint    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name   string  `json:"name" gorm:"uniqueIndex;not null"`
	Habits []Habit `json:"habits" gorm:"foreignKey:CategoryID"`
}
