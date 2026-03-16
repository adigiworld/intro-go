package server

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func GetAllSubjects(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// /api/subjects?id=1 endpoint will return subject with id 1 in JSON format
	id := r.URL.Query().Get("id")
	if id != "" {
		idInt, err := strconv.Atoi(id)
		if err != nil {
			http.Error(w, "Invalid id parameter", http.StatusBadRequest)
			return
		}
		for _, subject := range subjects {
			if subject.Id == idInt {
				json.NewEncoder(w).Encode(subject)
				return
			}
		}
		http.NotFound(w, r)
		return
	}
	// /api/subjects endpoint will return all subjects in JSON format
	json.NewEncoder(w).Encode(subjects)
}

func PostSubject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var newSubject Subject
	err := json.NewDecoder(r.Body).Decode(&newSubject)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	newSubject.Id = len(subjects) + 1
	subjects = append(subjects, newSubject)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newSubject)
}
