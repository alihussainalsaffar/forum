package handlers

import (
	"database/sql"
	"fmt"
	"forum/dbase"
	"forum/utils"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	if err := dbase.ValidateSessionOrLogout(w, r); err != nil {
		utils.RenderError(w, "Session terminated"+err.Error(), http.StatusInternalServerError)
		return
	}

	uuid, err := utils.GetUserFromCookie(r)
	if err != nil || uuid == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	timeouterr := dbase.Db.CheckSession(w, uuid)
	if timeouterr != nil {
		utils.RenderError(w, "Session error: "+timeouterr.Error(), http.StatusUnauthorized)
		return
	}

	var notRegistered bool
	err = dbase.GetnotRegisteredQuery(uuid, &notRegistered)
	if err != nil {
		utils.RenderError(w, "Failed to check user type", http.StatusInternalServerError)
		return
	}

	if notRegistered {
		utils.RenderError(w, "Only registered users can create posts. Please register or log in.", http.StatusForbidden)
		return
	}

	if r.Method == http.MethodGet {
		rows, err := dbase.FetchAllCategoriesQuery()
		if err != nil {
			utils.RenderError(w, "Failed to load categories", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var categories []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err == nil {
				categories = append(categories, name)
			}
		}

		data := map[string]interface{}{
			"Categories": categories,
		}
		utils.InitTemplate(w, "templates/create_post.html", data)
		return
	}

	if r.Method == http.MethodPost {
		title := r.FormValue("title")
		content := r.FormValue("content")

		checkedCats := r.Form["categories"]

		categories := append([]string{}, checkedCats...)
		if len(categories) == 0 {
			categories = append([]string{}, "Other")
		}

		if title == "" || content == "" || strings.TrimSpace(title) == "" || strings.TrimSpace(content) == "" {
			utils.RenderError(w, "Title and content cannot be empty", http.StatusBadRequest)
			return
		}

		if len(content) > 1000 || len(title) > 100 {
			utils.RenderError(w, "Title and content cannot be longer than 100 characters and 1000 characters respectively", http.StatusBadRequest)
			return
		}
		cats := []string{
			"General Discussion",
			"Announcements",
			"Feedback & Suggestions",
			"Help & Support",
			"Programming",
			"Hardware",
			"Off-Topic",
			"Events",
			"News & Updates",
			"Guides & Tutorials",
			"Other",
		}
		for _, v := range categories {
			if !slices.Contains(cats, v) {
				utils.RenderError(w, "category not found!", http.StatusBadRequest)
				return
			}
		}

		res, err := dbase.InsertPostQuery(title, content, uuid)
		if err != nil {
			utils.RenderError(w, "Failed to create post: "+err.Error(), http.StatusInternalServerError)
			return
		}
		postID64, _ := res.LastInsertId()
		postID := int(postID64)

		for i := range categories {
			categories[i] = strings.TrimSpace(categories[i])
		}

		for _, cat := range categories {
			if cat == "" {
				continue
			}
			var catID int
			err := dbase.GetCategoryIDByNameQuery(cat, &catID)
			if err == sql.ErrNoRows {
				utils.RenderError(w, "Category '"+cat+"' does not exist. Please select from existing categories.", http.StatusBadRequest)
				return
			}
			if catID > 0 {
				err := dbase.InsertPostCategoryQuery(postID, catID)
				if err != nil {
					utils.RenderError(w, err.Error(), http.StatusInternalServerError)
				}
			}
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	utils.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func PostHandler(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, "/post/") {
		utils.RenderError(w, "Page not found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		utils.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.FormValue("comment") != "" && r.Method != http.MethodPost {
		utils.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	uuid, _ := utils.GetUserFromCookie(r)
	var notRegistered bool

	if uuid == "" {
		utils.RenderError(w, "Session error: session terminated", http.StatusUnauthorized)
		return
	}

	err := dbase.GetnotRegisteredQuery(uuid, &notRegistered)
	if err != nil {
		utils.RenderError(w, "Failed to check user type", http.StatusInternalServerError)
		return
	}

	var dbSessionID string
	err = dbase.GetSessionIdbyUUIDQuery(uuid, &dbSessionID)
	if err != nil {
		utils.RenderError(w, "Failed to fetch session from DB", http.StatusInternalServerError)
		return
	}

	sessionID, errSession := utils.GetSessionFromCookie(r)
	if errSession != nil || sessionID == "" {
		utils.RenderError(w, "Session error"+errSession.Error(), http.StatusUnauthorized)
		return
	}

	if sessionID != dbSessionID {
		utils.ClearUserCookie(w)
		utils.ClearSessionCookie(w)
		utils.RenderError(w, "Session terminated due to login from another device", http.StatusUnauthorized)
		return
	}

	timeouterr := dbase.Db.CheckSession(w, uuid)
	if timeouterr != nil {
		utils.RenderError(w, "Session error: "+timeouterr.Error(), http.StatusUnauthorized)
		return
	}

	postIDStr := strings.TrimPrefix(r.URL.Path, "/post/")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		utils.RenderError(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	var title, content, author string
	err = dbase.GetPostByIDQuery(postID, &title, &content, &author)
	if err != nil {
		utils.RenderError(w, "Post not found", http.StatusNotFound)
		return
	}

	catRows, err := dbase.CategoryRowsQuery(postID)
	if err != nil {
		utils.RenderError(w, err.Error(), http.StatusInternalServerError)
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

	if r.Method == http.MethodPost {

		uuid, _ := utils.GetUserFromCookie(r)
		var notRegistered bool

		err = dbase.GetnotRegisteredQuery(uuid, &notRegistered)
		if err != nil {
			utils.RenderError(w, "Failed to check user type", http.StatusInternalServerError)
			return
		}

		if uuid == "" {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		if notRegistered {
			http.Redirect(w, r, "/post/"+postIDStr+"?error=guest_comment", http.StatusSeeOther)
			return
		}

		var dbSessionID string
		err = dbase.GetSessionIdbyUUIDQuery(uuid, &dbSessionID)
		if err != nil {
			utils.RenderError(w, "Failed to fetch session from DB", http.StatusInternalServerError)
			return
		}

		sessionID, errSession := utils.GetSessionFromCookie(r)
		if errSession != nil || sessionID == "" {
			utils.RenderError(w, "Session error"+errSession.Error(), http.StatusUnauthorized)
			return
		}

		if sessionID != dbSessionID {
			utils.ClearUserCookie(w)
			utils.ClearSessionCookie(w)
			utils.RenderError(w, "Session terminated due to login from another device", http.StatusUnauthorized)
			return
		}

		timeouterr := dbase.Db.CheckSession(w, uuid)
		if timeouterr != nil {
			utils.RenderError(w, "Session error: "+timeouterr.Error(), http.StatusUnauthorized)
			return
		}

		content := r.FormValue("comment")
		if strings.TrimSpace(content) == "" {
			utils.RenderError(w, "Comment cannot be empty", http.StatusBadRequest)
			return
		}

		err = dbase.InsertCommentQuery(content, uuid, postID)
		if err != nil {
			if err == utils.ErrCommentTooLong {
				http.Redirect(w, r, "/post/"+postIDStr+"?error=comment_too_long", http.StatusSeeOther)
				return
			}
			utils.RenderError(w, "Failed to add comment", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)
		return
	}

	rows, err := dbase.GetCommentsByPostIDQuery(postID)
	if err != nil {
		utils.RenderError(w, "Failed to load comments", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var comments []map[string]string
	for rows.Next() {
		var cID int
		var cContent, cAuthor string
		var cLikes, cDislikes int
		if err := rows.Scan(&cID, &cContent, &cAuthor, &cLikes, &cDislikes); err == nil {
			comments = append(comments, map[string]string{
				"ID":       fmt.Sprint(cID),
				"Author":   cAuthor,
				"Content":  cContent,
				"Likes":    fmt.Sprint(cLikes),
				"Dislikes": fmt.Sprint(cDislikes),
			})
		}
	}

	var likeCount, dislikeCount int
	errLike := dbase.CountLikesQuery(postID, &likeCount)
	errDislike := dbase.CountDislikesQuery(postID, &dislikeCount)
	if errLike != nil || errDislike != nil {
		utils.RenderError(w, errLike.Error()+errDislike.Error(), http.StatusInternalServerError)
		return
	}

	errorParam := r.URL.Query().Get("error")
	var errorMessage string
	switch errorParam {
	case "guest_like":
		errorMessage = "Guests cannot like posts or comments. Please register and login to like."
	case "guest_dislike":
		errorMessage = "Guests cannot dislike posts or comments. Please register and login to dislike."
	case "guest_comment":
		errorMessage = "Guests cannot comment on posts. Please register and login to comment."
	case "comment_too_long":
		errorMessage = "Comment cannot be longer than 500 characters"
	}

	data := map[string]interface{}{
		"Title":        title,
		"Content":      content,
		"Author":       author,
		"Categories":   strings.Join(categories, ", "),
		"Comments":     comments,
		"PostID":       postID,
		"Likes":        likeCount,
		"Dislikes":     dislikeCount,
		"UserLoggedIn": notRegistered,
		"ErrorMessage": errorMessage,
	}
	utils.InitTemplate(w, "templates/post.html", data)
}
