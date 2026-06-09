package main

import (
	"encoding/json"
	"io"
	"net/http"
)

type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

var tasks = []Task{
	{ID: 1, Title: "Купить молоко", Status: "в процессе"},
}

func GetTasks(w http.ResponseWriter, r *http.Request) {

	data, _ := json.Marshal(tasks)

	w.Write(data)
}

func PostTasks(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	body, _ := io.ReadAll(r.Body)

	var newTask Task
	json.Unmarshal(body, &newTask)
	tasks = append(tasks, newTask)

	w.WriteHeader(http.StatusCreated)
}
func PutTasks(w http.ResponseWriter, r *http.Request) {

}
func DeleteTasks(w http.ResponseWriter, r *http.Request) {

}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tasks", GetTasks)
	mux.HandleFunc("POST /tasks", PostTasks)
	mux.HandleFunc("PUT /tasks", PutTasks)
	mux.HandleFunc("DELETE /tasks", DeleteTasks)

	http.ListenAndServe(":8080", mux)
}
