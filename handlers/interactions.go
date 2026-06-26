package handlers

import (
	"forum/dbase"
	"forum/utils"
	"net/http"
	"strconv"
)

func LikeHandler(w http.ResponseWriter, r *http.Request) {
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

	if err != nil || notRegistered {

		postID := r.FormValue("post_id")
		if postID == "" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/post/"+postID+"?error=guest_like", http.StatusSeeOther)
		return
	}

	if err := dbase.ValidateSessionOrLogout(w, r); err != nil {
		utils.RenderError(w, "Session terminated"+err.Error(), http.StatusInternalServerError)
		return
	}

	if r.Method != http.MethodPost {
		utils.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.FormValue("post_id")
	if postID == "" {
		utils.RenderError(w, "Missing post ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(postID)
	if err != nil {
		utils.RenderError(w, "post ID error"+err.Error(), http.StatusInternalServerError)
		return
	}

	isLiked, err := dbase.RemoveLikeIfExists(uuid, id)
	if err != nil {
		utils.RenderError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if isLiked {
		http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
		return
	}

	err = dbase.DeleteInteractionQuery(uuid, id)
	if err != nil {
		utils.RenderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = dbase.InsertInteractionQuery(uuid, id, 1, 0)
	if err != nil {
		utils.RenderError(w, "Failed to like post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}

func DislikeHandler(w http.ResponseWriter, r *http.Request) {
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
	if err != nil || notRegistered {
		postID := r.FormValue("post_id")
		if postID == "" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/post/"+postID+"?error=guest_dislike", http.StatusSeeOther)
		return
	}

	if err := dbase.ValidateSessionOrLogout(w, r); err != nil {
		utils.RenderError(w, "Session terminated"+err.Error(), http.StatusInternalServerError)
		return
	}
	if r.Method != http.MethodPost {
		utils.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.FormValue("post_id")
	if postID == "" {
		utils.RenderError(w, "Missing post ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(postID)
	if err != nil {
		utils.RenderError(w, "post ID error"+err.Error(), http.StatusInternalServerError)
		return
	}

	isDisliked, err := dbase.RemoveDislikeIfExists(uuid, id)
	if err != nil {
		utils.RenderError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if isDisliked {
		http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
		return
	}

	err = dbase.DeleteInteractionQuery(uuid, id)
	if err != nil {
		utils.RenderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = dbase.InsertInteractionQuery(uuid, id, 0, 1)
	if err != nil {
		utils.RenderError(w, "Failed to dislike post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}

func CommentLikeHandler(w http.ResponseWriter, r *http.Request) {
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
	if err != nil || notRegistered {
		postID := r.FormValue("post_id")
		if postID == "" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/post/"+postID+"?error=guest_like", http.StatusSeeOther)
		return
	}

	if err := dbase.ValidateSessionOrLogout(w, r); err != nil {
		utils.RenderError(w, "Session terminated"+err.Error(), http.StatusInternalServerError)
		return
	}

	if r.Method != http.MethodPost {
		utils.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.FormValue("post_id")
	if postID == "" {
		utils.RenderError(w, "Missing post ID", http.StatusBadRequest)
		return
	}

	commentID := r.FormValue("comment_id")
	if commentID == "" {
		utils.RenderError(w, "Missing comment ID", http.StatusBadRequest)
		return
	}

	commentIDInt, err := strconv.Atoi(commentID)
	if err != nil {
		utils.RenderError(w, "comment ID error"+err.Error(), http.StatusInternalServerError)
		return
	}

	var isLiked bool
	err = dbase.HasUserLikedCommentQuery(uuid, commentIDInt, &isLiked)
	if err != nil {
		utils.RenderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if isLiked {
		err = dbase.DeleteCommentInteractionQuery(uuid, commentIDInt)
		if err != nil {
			utils.RenderError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
		return
	}

	err = dbase.DeleteCommentInteractionQuery(uuid, commentIDInt)
	if err != nil {
		utils.RenderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = dbase.InsertCommentInteractionQuery(uuid, commentIDInt, 1, 0)
	if err != nil {
		utils.RenderError(w, "Failed to like comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}

func CommentDislikeHandler(w http.ResponseWriter, r *http.Request) {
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
	if err != nil || notRegistered {
		postID := r.FormValue("post_id")
		if postID == "" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/post/"+postID+"?error=guest_dislike", http.StatusSeeOther)
		return
	}

	if err := dbase.ValidateSessionOrLogout(w, r); err != nil {
		utils.RenderError(w, "Session terminated"+err.Error(), http.StatusInternalServerError)
		return
	}

	if r.Method != http.MethodPost {
		utils.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.FormValue("post_id")
	if postID == "" {
		utils.RenderError(w, "Missing post ID", http.StatusBadRequest)
		return
	}

	commentID := r.FormValue("comment_id")
	if commentID == "" {
		utils.RenderError(w, "Missing comment ID", http.StatusBadRequest)
		return
	}

	commentIDInt, err := strconv.Atoi(commentID)
	if err != nil {
		utils.RenderError(w, "comment ID error"+err.Error(), http.StatusInternalServerError)
		return
	}

	var isDisliked bool
	err = dbase.HasUserDislikedCommentQuery(uuid, commentIDInt, &isDisliked)
	if err != nil {
		utils.RenderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if isDisliked {
		err = dbase.DeleteCommentInteractionQuery(uuid, commentIDInt)
		if err != nil {
			utils.RenderError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
		return
	}

	err = dbase.DeleteCommentInteractionQuery(uuid, commentIDInt)
	if err != nil {
		utils.RenderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = dbase.InsertCommentInteractionQuery(uuid, commentIDInt, 0, 1)
	if err != nil {
		utils.RenderError(w, "Failed to dislike comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}
