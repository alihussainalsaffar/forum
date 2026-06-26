package handlers

import (
	"database/sql"
	"fmt"
	"forum/dbase"
	"forum/utils"
	"net/http"
	"strings"
)

func FilterHandler(w http.ResponseWriter, r *http.Request) {
	categories := r.URL.Query()["category"] 
	filterType := r.URL.Query().Get("filter")

	uuid, err_uuid := utils.GetUserFromCookie(r)
	if err_uuid != nil {
		utils.RenderError(w, "Failed to get user from cookie", http.StatusInternalServerError)
		return
	}

	var usernotRegistered bool
	erruser := dbase.GetnotRegisteredQuery(uuid, &usernotRegistered)
	if erruser != nil {
		utils.RenderError(w, "Failed to check user type", http.StatusInternalServerError)
		return
	}

	if usernotRegistered && (filterType == "myposts" || filterType == "mylikes") {
		utils.RenderError(w, "Only registered users can filter by My Posts or My Likes.", http.StatusForbidden)
		return
	} else if usernotRegistered && (filterType != "category") {
		utils.RenderError(w, "Bad Filter / Method", http.StatusBadRequest)
		return
	} else if filterType == "category" && len(categories) == 0 {
		utils.RenderError(w, "Can't search for empty categories", http.StatusBadRequest)
		return
	} else if filterType == "" && len(categories) == 0 {
		utils.RenderError(w, "Can't search for empty filter", http.StatusBadRequest)
		return
	}

	if (r.Method != http.MethodGet && filterType == "category") ||
		(r.Method != http.MethodPost && len(categories) == 0) {
		utils.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := dbase.ValidateSessionOrLogout(w, r); err != nil {
		utils.RenderError(w, "Session terminated "+err.Error(), http.StatusInternalServerError)
		return
	}

	timeouterr := dbase.Db.CheckSession(w, uuid)
	if timeouterr != nil {
		utils.RenderError(w, "Session error: "+timeouterr.Error(), http.StatusUnauthorized)
		return
	}

	var rows *sql.Rows
	var err error
	var label string

	switch {
	case len(categories) > 0:
		label = "Categories: " + strings.Join(categories, ", ")
		rows, err = dbase.GetPostsByCategoriesQuery(categories) 
		if err != nil {
			utils.RenderError(w, err.Error(), http.StatusInternalServerError)
			return
		}

	case filterType == "myposts" && uuid != "":
		label = "My Posts"
		rows, err = dbase.GetPostsByUserQuery(uuid)
		if err != nil {
			utils.RenderError(w, err.Error(), http.StatusInternalServerError)
			return
		}

	case filterType == "mylikes" && uuid != "":
		label = "My Liked Posts"
		rows, err = dbase.GetLikedPostsByUserQuery(uuid)
		if err != nil {
			utils.RenderError(w, err.Error(), http.StatusInternalServerError)
			return
		}

	default:
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	defer rows.Close()

	var posts []map[string]string
	for rows.Next() {
		var id int
		var title, content, author string
		rows.Scan(&id, &title, &content, &author)

		categories, _ := dbase.GetCategoriesByPostID(id)

		posts = append(posts, map[string]string{
			"ID":         fmt.Sprint(id),
			"Title":      title,
			"Content":    content,
			"Author":     author,
			"Categories": strings.Join(categories, ", "),
		})
	}

	var notRegistered bool
	usererr := dbase.GetnotRegisteredQuery(uuid, &notRegistered)
	if usererr != nil {
		utils.RenderError(w, "Failed to check user", http.StatusInternalServerError)
		return
	}

	// Render template
	data := map[string]interface{}{
		"FilterLabel":  label,
		"UserLoggedIn": notRegistered,
		"Posts":        posts,
	}
	utils.InitTemplate(w, "templates/filter.html", data)
}
