package models

import "github.com/lib/pq"

type Profile struct {
	ID       uint   `json:"-" gorm:"primaryKey"` // Optional: hide ID from profile endpoint
	Name     string `json:"name"`
	Title    string `json:"title"`
	Bio      string `json:"bio"`
	Email    string `json:"email"`
	Location string `json:"location"`
}

type Project struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	TechStack   pq.StringArray `json:"tech_stack" gorm:"type:text[]"`
	Link        string         `json:"link"`
}

type Skill struct {
	ID       uint           `json:"id" gorm:"primaryKey"`
	Category string         `json:"category"`
	Items    pq.StringArray `json:"items" gorm:"type:text[]"`
}
