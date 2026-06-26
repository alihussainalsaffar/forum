package handlers

import (
	"database/sql"
	"fmt"
	"forum/dbase"
	"forum/utils"
	"net/http"
	"strings"
	"text/template"
	"time"
)

var tpl *template.Template

// HomeHandler
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		utils.RenderError(w, "Page not found", http.StatusNotFound)
		return
	}

	userUUID, _ := utils.GetUserFromCookie(r)
	sessionID, _ := utils.GetSessionFromCookie(r)
	if userUUID != "" {
		timeouterr := dbase.Db.CheckSession(w, userUUID)
		if timeouterr != nil {
			utils.RenderError(w, "Session error: "+timeouterr.Error(), http.StatusUnauthorized)
			return
		}
	}

	if userUUID == "" || sessionID == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	var dbSessionID string
	err := dbase.GetSessionIdbyUUIDQuery(userUUID, &dbSessionID)
	if err != nil {
		utils.RenderError(w, "Failed to fetch session from DB", http.StatusInternalServerError)
		return
	}

	var NotRegistered bool
	err = dbase.GetnotRegisteredQuery(userUUID, &NotRegistered)
	if err != nil {
		utils.RenderError(w, "Failed to fetch notregistered from DB", http.StatusInternalServerError)
		return
	}
	if NotRegistered {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}

	if sessionID != dbSessionID {
		utils.ClearUserCookie(w)
		utils.ClearSessionCookie(w)
		utils.RenderError(w, "Session terminated due to login from another device", http.StatusUnauthorized)
		return
	}

	newSessionID, err := utils.GenerateUserID()
	if err != nil {
		utils.RenderError(w, "Failed to generate new session", http.StatusInternalServerError)
		return
	}

	err = dbase.UpdateSessionIDQuery(newSessionID, userUUID)
	if err != nil {
		utils.RenderError(w, "Failed to update session in DB", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     utils.SessionCookie,
		Value:    newSessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
		Expires:  time.Now().Add(1 * time.Hour),
	})

	_ = dbase.Db.RefreshSession(userUUID)

	rows, err := dbase.FetchPostsQuery()
	if err != nil {
		utils.RenderError(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]string
	for rows.Next() {
		var id int
		var title, content, author string
		if err := rows.Scan(&id, &title, &content, &author); err != nil {
			continue
		}

		var commentCount, likeCount int
		errComment := dbase.CountCommentsQuery(id, &commentCount)
		errLike := dbase.CountLikesQuery(id, &likeCount)

		if errComment != nil || errLike != nil {
			utils.RenderError(w, errComment.Error()+errLike.Error(), http.StatusInternalServerError)
			return
		}

		catRows, err := dbase.CategoryRowsQuery(id)
		if err != nil && err != sql.ErrNoRows {
			utils.RenderError(w, "error fetching categories"+err.Error(), http.StatusInternalServerError)
			return
		}

		var categories []string
		for catRows.Next() {
			var name string
			if err := catRows.Scan(&name); err == nil {
				categories = append(categories, name)
			}
		}
		catRows.Close()

		outCats := ""
		if len(categories) > 4 {
			outCats = strings.Join(categories[:3], ", ") + "..."
		} else {
			outCats = strings.Join(categories, ", ")
		}
		posts = append(posts, map[string]string{
			"ID":           fmt.Sprint(id),
			"Title":        title,
			"Content":      content,
			"Author":       author,
			"CommentCount": fmt.Sprint(commentCount),
			"LikeCount":    fmt.Sprint(likeCount),
			"Categories":   outCats,
		})
	}

	var notRegistered bool
	err = dbase.GetnotRegisteredQuery(userUUID, &notRegistered)
	if err != nil {
		utils.RenderError(w, "Failed to check user", http.StatusInternalServerError)
		return
	}

	var isLoggedIn bool
	err = dbase.GetLoggedInQueryByUUID(userUUID, &isLoggedIn)
	if err != nil {
		utils.RenderError(w, "Failed to check user", http.StatusInternalServerError)
		return
	}

	catRows, err := dbase.FetchAllCategoriesQuery()
	if err != nil {
		utils.RenderError(w, "Failed to load categories", http.StatusInternalServerError)
		return
	}
	defer catRows.Close()

	var categories []string
	for catRows.Next() {
		var name string
		if err := catRows.Scan(&name); err == nil {
			categories = append(categories, name)
		}
	}

	var username string
	if err := dbase.GetUsernameByUUIDQuery(userUUID, &username); err != nil {
		utils.RenderError(w, "Failed to fetch username", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"UUID":          userUUID,
		"Username":      username,
		"Posts":         posts,
		"NotRegistered": notRegistered,
		"Categories":    categories,
		"UserLoggedIn":  isLoggedIn,
	}
	utils.InitTemplate(w, "templates/home.html", data)
}

func HomeGuestHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/home_guest" {
		utils.RenderError(w, "Page not found", http.StatusNotFound)
		return
	}

	uuid, err := utils.GetUserFromCookie(r)
	if err != nil || uuid == "" {
		utils.RenderError(w, "session terminated (missing user cookie)", http.StatusUnauthorized)
		return
	}

	sessionCookie, err := r.Cookie(utils.SessionCookie)
	if err != nil || sessionCookie.Value == "" {
		utils.RenderError(w, "session terminated (missing session cookie)", http.StatusUnauthorized)
		return
	}

	var dbSessionID string
	err = dbase.GetSessionIDQuery(uuid, &dbSessionID)
	if err != nil {
		utils.RenderError(w, "failed to check session from database", http.StatusInternalServerError)
		return
	}

	if sessionCookie.Value != dbSessionID {
		utils.ClearUserCookie(w)
		utils.RenderError(w, "session terminated (session mismatch)", http.StatusUnauthorized)
		return
	}

	timeouterr := dbase.Db.CheckSession(w, uuid)
	if timeouterr != nil {
		utils.RenderError(w, "Session error: "+timeouterr.Error(), http.StatusUnauthorized)
		return
	}

	newSessionID, err := utils.GenerateUserID()
	if err != nil {
		utils.RenderError(w, "failed to refresh session", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     utils.SessionCookie,
		Value:    newSessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, 
	})

	err = dbase.UpdateSessionIDQuery(newSessionID, uuid)
	if err != nil {
		utils.RenderError(w, "Failed to update session", http.StatusInternalServerError)
		return
	}

	rows, err := dbase.FetchPostsQuery()
	if err != nil {
		utils.RenderError(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]string
	for rows.Next() {
		var id int
		var title, content, author string
		if err := rows.Scan(&id, &title, &content, &author); err != nil {
			continue
		}

		var commentCount, likeCount int
		errComment := dbase.CountCommentsQuery(id, &commentCount)
		errLike := dbase.CountLikesQuery(id, &likeCount)

		if errComment != nil || errLike != nil {
			utils.RenderError(w, errComment.Error()+errLike.Error(), http.StatusInternalServerError)
			return
		}

		catRows, err := dbase.CategoryRowsQuery(id)
		if err != nil && err != sql.ErrNoRows {
			utils.RenderError(w, "error fetching categories"+err.Error(), http.StatusInternalServerError)
			return
		}

		var categories []string
		for catRows.Next() {
			var name string
			if err := catRows.Scan(&name); err == nil {
				categories = append(categories, name)
			}
		}
		catRows.Close()

		outCats := ""
		if len(categories) > 4 {
			outCats = strings.Join(categories[:3], ", ") + "..."
		} else {
			outCats = strings.Join(categories, ", ")
		}
		posts = append(posts, map[string]string{
			"ID":           fmt.Sprint(id),
			"Title":        title,
			"Content":      content,
			"Author":       author,
			"CommentCount": fmt.Sprint(commentCount),
			"LikeCount":    fmt.Sprint(likeCount),
			"Categories":   outCats,
		})
	}

	var notRegistered bool
	err = dbase.GetnotRegisteredQuery(uuid, &notRegistered)
	if err != nil {
		utils.RenderError(w, "Failed to check user", http.StatusInternalServerError)
		return
	}

	catRows, err := dbase.FetchAllCategoriesQuery()
	if err != nil {
		utils.RenderError(w, "Failed to load categories", http.StatusInternalServerError)
		return
	}
	defer catRows.Close()

	var categories []string
	for catRows.Next() {
		var name string
		if err := catRows.Scan(&name); err == nil {
			categories = append(categories, name)
		}
	}

	data := map[string]interface{}{
		"UUID":          uuid,
		"Posts":         posts,
		"NotRegistered": notRegistered,
		"Categories":    categories,
		"UserLoggedIn":  notRegistered,
	}

	utils.InitTemplate(w, "templates/home_guest.html", data)
}
