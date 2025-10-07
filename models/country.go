package models

// Country represents the country model
type Country struct {
	BaseModel
	Name string `json:"name" gorm:"type:varchar(100);not null"`
	Code string `json:"code" gorm:"type:varchar(3);unique;not null"`
}
