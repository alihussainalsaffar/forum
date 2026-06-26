package main

import (
	"log"
	"net/http"

	"forum/dbase"
	"forum/handlers"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	Db, err := dbase.DBInitialize("forum")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
		return
	}

	errCat := dbase.InsertCategories(Db.Conn)
	if errCat != nil {
		log.Fatal("Failed to generate categories:", errCat)
		return
	}

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)
	http.HandleFunc("/guest", handlers.GuestHandler)
	http.HandleFunc("/home_guest", handlers.HomeGuestHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/create-post", handlers.CreatePostHandler)
	http.HandleFunc("/post/", handlers.PostHandler)
	http.HandleFunc("/like", handlers.LikeHandler)
	http.HandleFunc("/dislike", handlers.DislikeHandler)
	http.HandleFunc("/comment-like", handlers.CommentLikeHandler)
	http.HandleFunc("/comment-dislike", handlers.CommentDislikeHandler)
	http.HandleFunc("/filter", handlers.FilterHandler)
	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/favicon.ico")
	})
	http.HandleFunc("/verify-otp", handlers.VerifyOTPHandler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
