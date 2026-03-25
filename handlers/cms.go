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
		Profile:  store.CurrentProfile,
		Projects: store.Projects,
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

		store.CurrentProfile.Name = r.FormValue("name")
		store.CurrentProfile.Title = r.FormValue("title")
		store.CurrentProfile.Bio = r.FormValue("bio")
		store.CurrentProfile.Email = r.FormValue("email")
		store.CurrentProfile.Location = r.FormValue("location")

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
			ID:          store.NextProjectID(),
			Title:       r.FormValue("title"),
			Description: r.FormValue("description"),
			TechStack:   techStack,
			Link:        r.FormValue("link"),
		}

		store.Projects = append(store.Projects, newProject)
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

		for i, p := range store.Projects {
			if p.ID == id {
				store.Projects = append(store.Projects[:i], store.Projects[i+1:]...)
				break
			}
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
