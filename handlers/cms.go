package handlers

import (
	"net/http"
	"portfolio-backend/models"
	"portfolio-backend/store"
	"strconv"
	"strings"
	"text/template"
)

var tmpl = template.Must(template.ParseFiles("templates/admin.html"))

type AdminData struct {
	Profile  models.Profile
	Projects []models.Project
}

func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	data := AdminData{
		Profile:  store.GetProfile(),
		Projects: store.GetProjects(),
	}
	tmpl.Execute(w, data)
}

func UpdateProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Failed to parse form", http.StatusBadRequest)
			return
		}

		profile := store.GetProfile()
		profile.Name = r.FormValue("name")
		profile.Title = r.FormValue("title")
		profile.Bio = r.FormValue("bio")
		profile.Email = r.FormValue("email")
		profile.Location = r.FormValue("location")
		
		store.UpdateProfile(profile)

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func AddProject(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Failed to parse form", http.StatusBadRequest)
			return
		}

		techStackStr := r.FormValue("tech_stack")
		var techStack []string
		for _, tech := range strings.Split(techStackStr, ",") {
			techStack = append(techStack, strings.TrimSpace(tech))
		}

		newProject := models.Project{
			Title:       r.FormValue("title"),
			Description: r.FormValue("description"),
			TechStack:   techStack,
			Link:        r.FormValue("link"),
		}

		store.AddProject(newProject)
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func DeleteProject(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		idStr := r.URL.Query().Get("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		store.DeleteProject(uint(id))

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
