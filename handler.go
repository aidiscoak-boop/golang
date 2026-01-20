package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

var posts []Post
var nextID = 1

func createPost(w http.ResponseWriter, r *http.Request) {
	var post Post
	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		http.Error(w, "Invalid Json", http.StatusBadRequest)
		return
	}
if post.Username=="" || post.Password=="" || post.Email==""{
	http.Error(w, "Invalid Json", http.StatusBadRequest)
	return
}

	fmt.Println(post)

	post.ID = nextID
	nextID++

	posts = append(posts, post)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)

	query:=`INSERT INTO posts (username, email, password) VALUES ($1, $2, $3)`
	_,err:=DB.Exec(context.Background(),query,post.Username,post.Email,post.Password)
	if err!=nil{
		log.Fatal("Error creating post:", err)
	}
	fmt.Println("Post created successfully")

}

func getPosts(w http.ResponseWriter, r *http.Request) {
	var id int

		if err := json.NewDecoder(r.Body).Decode(&id); err != nil {
			if id==0{
				rows, err := DB.Query(context.Background(),"SELECT id, username, email, password FROM posts")
			if err != nil {
				log.Fatal("Error getting posts:", err)
			}
			defer rows.Close()
			}
		}
	// var posts []Post
	// for rows.Next() {
	// 	var post Post
	// 	if err := rows.Scan(&post.ID, &post.Username, &post.Email, &post.Password); err != nil {
	// 		log.Fatal("Error scanning post:", err)
	// 	}
	// 	posts = append(posts, post)
	// }

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(posts)

}
