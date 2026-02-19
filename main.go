package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const quotas = 3
const waitingList = 2

type Person struct {
	Name string `json: "name"`
}

//Slice
var participant []Person
var waiting []Person

func register(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost {
		http.Error(w, "Use POST", http.StatusMethodNotAllowed)
		return
	}

	var p Person
	json.NewDecoder(r.Body).Decode(&p)

	if p.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	if len(participant) < quotas {
		participant = append(participant, p)
		fmt.Fprintf(w, "%s is registered", p.Name)
		return
	}

	if len(waiting) < waitingList {
		waiting = append(waiting, p)
		fmt.Fprintf(w, "%s is waiting", p.Name)
		return
	}


	fmt.Fprintf(w, "%s is rejected", p.Name)
}

func getPersons(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	result := map[string][]Person{
		"participants": participant,
		"waiting":      waiting,
	}

	json.NewEncoder(w).Encode(result)
}

func main() {
	http.HandleFunc("/register", register)
	http.HandleFunc("/persons", getPersons)
	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)
}