package db

import (
	"time"
)

type User struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type Course struct {
	CourseID          int       `json:"course_id"`
	CourseName        string    `json:"course_name"`
	CourseDescription string    `json:"course_description"`
	CreatedAt         time.Time `json:"created_at"`
}

type Enrollment struct {
	EnrollmentID int       `json:"enrollment_id"`
	UserID       int       `json:"user_id"`
	CourseID     int       `json:"course_id"`
	EnrolledAt   time.Time `json:"enrolled_at"`
}

type Sertifikasi struct {
	SertifikasiID     int       `json:"sertifikasi_id"`
	UserID            int       `json:"user_id"`
	CourseID          int       `json:"course_id"`
	SertifikasiDate   time.Time `json:"sertifikasi_date"`
	SertifikasiStatus string    `json:"sertifikasi_status"`
}

type Poll struct {
	PollID      int       `json:"poll_id"`
	PollName    string    `json:"poll_name"`
	Description string    `json:"description"`
	UserID      int       `json:"user_id"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
