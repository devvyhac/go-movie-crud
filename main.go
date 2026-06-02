package main

import (
	"fmt"
	"net/http"
	"sync"
)

type Movie struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	FirstName string `json:"firstname"`
	LastName string `json:"lastname"`
}

type MoviesDB struct {
	filename string
	movies []Movie
	mutex sync.Mutex
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", getMovies)
	mux.HandleFunc("/{id}", getMovie)
	mux.HandleFunc("/add", addMovie)
	mux.HandleFunc("/edit/{id}", editMovie)
	mux.HandleFunc("/remove/{id}", removeMovie)

	fmt.Println("Server started on port 8000")
	if err := http.ListenAndServe(":8000", mux); err != nil {
		fmt.Println(err)
	}
}