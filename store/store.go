package store

import "portfolio-backend/models"

var CurrentProfile = models.Profile{
	Name:     "Max Cloud",
	Title:    "Full-Stack Developer",
	Bio:      "I build premium, performant, and stunning web applications with modern technologies.",
	Email:    "hello@example.com",
	Location: "Jakarta, Indonesia",
}

var Projects = []models.Project{
	{
		ID:          1,
		Title:       "Premium E-Commerce",
		Description: "A high-performance modern e-commerce platform with glassmorphism UI.",
		TechStack:   []string{"Next.js", "Go", "PostgreSQL"},
		Link:        "https://example.com/project1",
	},
	{
		ID:          2,
		Title:       "Dynamic Analytics Dashboard",
		Description: "Real-time analytics dashboard with smooth data visualization.",
		TechStack:   []string{"React", "Node.js", "D3.js"},
		Link:        "https://example.com/project2",
	},
}

var Skills = []models.Skill{
	{
		Category: "Frontend",
		Items:    []string{"React", "Next.js", "TypeScript", "Vite", "Vanilla CSS", "Framer Motion"},
	},
	{
		Category: "Backend",
		Items:    []string{"Go", "Node.js", "PostgreSQL", "REST APIs", "Docker", "Redis"},
	},
}

func NextProjectID() int {
	maxID := 0
	for _, p := range Projects {
		if p.ID > maxID {
			maxID = p.ID
		}
	}
	return maxID + 1
}
