
package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"5803024017/goroutine/internal/concurrent"
	"github.com/gorilla/mux"
)

// Handler POST /users
func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"message": "User created (dummy handler)"}`))
}

// Handler POST /courses
func CreateCourseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"message": "Course created (dummy handler)"}`))
}

func GetCoursesHandler(w http.ResponseWriter, r *http.Request) {
	courses, err := concurrent.GetAllCourses()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get courses: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(courses)
}

func GetEnrollmentsHandler(w http.ResponseWriter, r *http.Request) {
	enrollments, err := concurrent.GetAllEnrollments()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get enrollments: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(enrollments)
}

func GetSertifikasiHandler(w http.ResponseWriter, r *http.Request) {
	sertifikasis, err := concurrent.GetAllSertifikasi()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get sertifikasi: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sertifikasis)
}

func GetUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	user, err := concurrent.GetUserByID(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get user: %v", err), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func GetCourseHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid course ID", http.StatusBadRequest)
		return
	}
	course, err := concurrent.GetCourseByID(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get course: %v", err), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(course)
}

func GetPollsHandler(w http.ResponseWriter, r *http.Request) {
	polls, err := concurrent.GetAllPolls()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get polls: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(polls)
}

func GetPollHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid poll ID", http.StatusBadRequest)
		return
	}
	poll, err := concurrent.GetPollByID(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get poll: %v", err), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(poll)
}

func GetUsersHandler(w http.ResponseWriter, r *http.Request) {
	users, err := concurrent.GetAllUsers()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get users: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
