package main

import (
	"5803024017/goroutine/internal/concurrent"
	"5803024017/goroutine/internal/handlers"
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
)

// printSection prints a neat, consistent section header to the console.
func printSection(title string) {
	fmt.Println()
	fmt.Println("========================================")
	fmt.Printf(" %s\n", title)
	fmt.Println("========================================")
}

// main is the single entry point for the application.
func main() {

	// --- Start of Concurrency Demonstrations ---

	printSection("Tugas 1.1: Proses Sertifikasi")
	var wg1 sync.WaitGroup
	for i := 1; i <= 50; i++ {
		wg1.Add(1)
		go func(userID int) {
			defer wg1.Done()
			concurrent.ProsesSertifikasi(userID)
		}(i)
	}
	wg1.Wait()
	fmt.Println("✔ Selesai sertifikasi!")

	printSection("Tugas 1.2: Connection Pooling")
	dbManager := concurrent.NewDBManager(5)
	var wg2 sync.WaitGroup
	for i := 1; i <= 20; i++ {
		wg2.Add(1)
		go func(id int) {
			defer wg2.Done()
			dbManager.EksekusiQuery(fmt.Sprintf("SELECT * FROM dummy WHERE id=%d", id), id)
		}(i)
	}
	wg2.Wait()
	fmt.Println("✔ Selesai connection pooling!")

	printSection("Tugas 1.3: Worker Pool Live Poll")
	jobs := make(chan int, 10)
	var wg3 sync.WaitGroup
	for w := 1; w <= 5; w++ {
		wg3.Add(1)
		go func(workerID int) {
			defer wg3.Done()
			concurrent.PollJobWorker(workerID, jobs)
		}(w)
	}
	for j := 1; j <= 100; j++ {
		jobs <- j
	}
	close(jobs)
	wg3.Wait()
	fmt.Println("✔ Selesai worker pool!")

	printSection("Tugas 2.1 & 2.2: Context (Timeout & Value)")
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	ctx = context.WithValue(ctx, concurrent.CtxKey("UserID"), "REQ-456")
	err := concurrent.FetchRiwayatKursus(ctx)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	printSection("Tugas 2.3: Idempotent Enrollment")
	var wg4 sync.WaitGroup
	enrollmentKey := "COURSE-GO-2024-USER1"
	for i := 1; i <= 5; i++ {
		wg4.Add(1)
		go func(id int) {
			defer wg4.Done()
			result := concurrent.EnrollCourseIdempotent(enrollmentKey)
			fmt.Printf("Goroutine %d mendapat hasil: %s\n", id, result)
		}(i)
	}
	wg4.Wait()
	fmt.Println("✔ Selesai idempotent enrollment!")
	fmt.Println("Hanya 1 goroutine yang memproses, sisanya mendapat hasil yang sama")

	StartAPIServer()
}

// StartAPIServer initializes and starts the HTTP API server.
func StartAPIServer() {
	r := mux.NewRouter()

	// Root handler
	r.HandleFunc("/", homeHandler).Methods("GET")

	// API routes
	r.HandleFunc("/users", handlers.GetUsersHandler).Methods("GET")
	r.HandleFunc("/users", handlers.CreateUserHandler).Methods("POST")
	r.HandleFunc("/courses", handlers.GetCoursesHandler).Methods("GET")
	r.HandleFunc("/courses", handlers.CreateCourseHandler).Methods("POST")
	r.HandleFunc("/enrollments", handlers.GetEnrollmentsHandler).Methods("GET")
	r.HandleFunc("/sertifikasi", handlers.GetSertifikasiHandler).Methods("GET")
	r.HandleFunc("/polls", handlers.GetPollsHandler).Methods("GET")
	r.HandleFunc("/users/{id}", handlers.GetUserHandler).Methods("GET")
	r.HandleFunc("/courses/{id}", handlers.GetCourseHandler).Methods("GET")
	r.HandleFunc("/polls/{id}", handlers.GetPollHandler).Methods("GET")

	// Add CORS middleware
	r.Use(corsMiddleware)

	fmt.Println("🚀Server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

// Handler untuk root '/'
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "API server is running!"}`))
}

// corsMiddleware adds necessary CORS headers to responses.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
