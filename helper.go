package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
)

func IsMethodAllowed(res http.ResponseWriter, req *http.Request, method string) error {

	if req.Method != method {
		res.WriteHeader(http.StatusMethodNotAllowed)
		res.Write([]byte("Method not allowed!"))
		fmt.Println("Method not allowed!")
		return errors.New("error")
	}

	return nil
}

func FetchMovies(res http.ResponseWriter) {
	file, err := os.ReadFile(db.filename)
	if err != nil {
		ErrorHelper(res, err)
		return
	}

	if err := json.Unmarshal(file, &db.movies); err != nil {
		ErrorHelper(res, err)
		return
	}
}


func SaveMovie(res http.ResponseWriter) {
	data, err := json.MarshalIndent(db.movies, "", "\t")
	if err != nil {
		ErrorHelper(res, err)
		return
	}

	if err := os.WriteFile(db.filename, data, 0644); err != nil {
		ErrorHelper(res, err)
		return
	}
}

func ErrorHelper(res http.ResponseWriter, err error) {
	fmt.Println(err)
	res.WriteHeader(http.StatusInternalServerError)
	res.Write([]byte(err.Error()))
	fmt.Println(err)
}