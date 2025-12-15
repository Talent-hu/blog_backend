package model

type Model struct {
	ID        uint       `gorm:"primarykey"`
	CreatedAt LocalTime  `json:"createdAt"`
	UpdatedAt LocalTime  `json:"updatedAt"`
	DeletedAt *LocalTime `gorm:"index" json:"deletedAt"`
}
