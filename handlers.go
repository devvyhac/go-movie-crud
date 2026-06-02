package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
)

var db = MoviesDB{filename: "movies.json", movies: make([]Movie, 0)}

func removeMovie(res http.ResponseWriter, req *http.Request) {
	if err := IsMethodAllowed(res, req, http.MethodDelete); err != nil {
		fmt.Println(err)
		return
	}
	db.mutex.Lock()
	defer db.mutex.Unlock()

	FetchMovies(res)

	id := req.PathValue("id")

	if exists := slices.ContainsFunc(db.movies, func(movie Movie) bool {
		if movie.ID == id {
			index := slices.Index(db.movies, movie)
			db.movies = append(db.movies[:index], db.movies[index+1:]...)
			SaveMovie(res)
			json.NewEncoder(res).Encode(db.movies)
			return true
		}
		return false
	}); exists == false {
		res.Write([]byte("Movie doesn't exist!"))
	}
}

func editMovie(res http.ResponseWriter, req *http.Request) {
	if err := IsMethodAllowed(res, req, http.MethodPut); err != nil {
		fmt.Println(err)
		return
	}
	
	db.mutex.Lock()
	defer db.mutex.Unlock()

	FetchMovies(res)

	res.Header().Set("Content-Type", "application/json")
	var body Movie

	json.NewDecoder(req.Body).Decode(&body)

	for index, movie := range db.movies {
		if movie.ID == body.ID {
			db.movies[index] = body
			SaveMovie(res)
			json.NewEncoder(res).Encode(db.movies)
			return
		}
	}
}

func getMovies(res http.ResponseWriter, _ *http.Request) {
	db.mutex.Lock()
	defer db.mutex.Unlock()
	
	FetchMovies(res)

	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(db.movies)
}

func getMovie(res http.ResponseWriter, req *http.Request) {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	FetchMovies(res)
	
	res.Header().Set("Content-Type", "application/json")
	id := req.PathValue("id")
	for _, movie := range db.movies {
		if movie.ID == id {
			json.NewEncoder(res).Encode(movie)
			return
		}
	}
}

func addMovie(res http.ResponseWriter, req *http.Request) {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	FetchMovies(res)
	if err := IsMethodAllowed(res, req, http.MethodPost); err != nil {
		fmt.Println(err)
		return
	}

	id := strconv.Itoa(rand.IntN(1000000000))
	var movie Movie
	json.NewDecoder(req.Body).Decode(&movie)
	movie.ID = id
	db.movies = append(db.movies, movie)
	SaveMovie(res)
	json.NewEncoder(res).Encode(db.movies)
}