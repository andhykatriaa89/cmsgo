package store

import (
	"log"
	"os"
	"portfolio-backend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Println("DATABASE_URL not set, using default for local testing")
		dsn = "host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = db.AutoMigrate(&models.Profile{}, &models.Project{}, &models.Skill{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	DB = db

	// Seed data if empty
	var count int64
	DB.Model(&models.Profile{}).Count(&count)
	if count == 0 {
		DB.Create(&models.Profile{
			Name:     "Max Cloud",
			Title:    "Full-Stack Developer",
			Bio:      "I build premium, performant, and stunning web applications with modern technologies.",
			Email:    "hello@example.com",
			Location: "Jakarta, Indonesia",
		})
	}

	DB.Model(&models.Skill{}).Count(&count)
	if count == 0 {
		DB.Create(&models.Skill{
			Category: "Frontend",
			Items:    []string{"React", "Next.js", "TypeScript", "Vite", "Vanilla CSS", "Framer Motion"},
		})
		DB.Create(&models.Skill{
			Category: "Backend",
			Items:    []string{"Go", "Node.js", "PostgreSQL", "REST APIs", "Docker", "Redis"},
		})
	}
}

func GetProfile() models.Profile {
	var profile models.Profile
	DB.First(&profile)
	return profile
}

func UpdateProfile(profile models.Profile) {
	DB.Model(&models.Profile{}).Where("1 = 1").Updates(profile)
}

func GetProjects() []models.Project {
	var projects []models.Project
	DB.Find(&projects)
	return projects
}

func AddProject(project models.Project) {
	DB.Create(&project)
}

func DeleteProject(id uint) {
	DB.Delete(&models.Project{}, id)
}

func GetSkills() []models.Skill {
	var skills []models.Skill
	DB.Find(&skills)
	return skills
}
