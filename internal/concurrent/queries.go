package concurrent

import (
	"5803024017/goroutine/internal/db"
	"database/sql"
	"fmt"
	"sync"
)

// Concurrently fetch users, courses, and enrollments
type ConcurrentResults struct {
	Users       []db.User
	UsersErr    error
	Courses     []db.Course
	CoursesErr  error
	Enrollments []db.Enrollment
	EnrollErr   error
}

func GetAllDataConcurrent() ConcurrentResults {
	var wg sync.WaitGroup
	results := ConcurrentResults{}

	wg.Add(3)

	go func() {
		defer wg.Done()
		users, err := GetAllUsers()
		results.Users = users
		results.UsersErr = err
	}()

	go func() {
		defer wg.Done()
		courses, err := GetAllCourses()
		results.Courses = courses
		results.CoursesErr = err
	}()

	go func() {
		defer wg.Done()
		enrollments, err := GetAllEnrollments()
		results.Enrollments = enrollments
		results.EnrollErr = err
	}()

	wg.Wait()
	return results
}

// GetAllUsers retrieves all users from the database
func GetAllUsers() ([]db.User, error) {
	var users []db.User
	conn, err := sql.Open("postgres", db.GetConnectionString())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}
	defer conn.Close()
	rows, err := conn.Query("SELECT user_id, username, email FROM users ORDER BY user_id")
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var user db.User
		err := rows.Scan(&user.UserID, &user.Username, &user.Email)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %v", err)
		}
		users = append(users, user)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %v", err)
	}
	return users, nil
}

// GetAllCourses retrieves all courses from the database
func GetAllCourses() ([]db.Course, error) {
	var courses []db.Course
	conn, err := sql.Open("postgres", db.GetConnectionString())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}
	defer conn.Close()
	rows, err := conn.Query("SELECT course_id, course_name, course_description, created_at FROM courses ORDER BY course_id")
	if err != nil {
		return nil, fmt.Errorf("failed to query courses: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var course db.Course
		err := rows.Scan(&course.CourseID, &course.CourseName, &course.CourseDescription, &course.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan course: %v", err)
		}
		courses = append(courses, course)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %v", err)
	}
	return courses, nil
}

// GetAllEnrollments retrieves all enrollments from the database
func GetAllEnrollments() ([]db.Enrollment, error) {
	var enrollments []db.Enrollment
	conn, err := sql.Open("postgres", db.GetConnectionString())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}
	defer conn.Close()
	rows, err := conn.Query("SELECT enrollment_id, user_id, course_id, enrolled_at FROM enrollment ORDER BY enrollment_id")
	if err != nil {
		return nil, fmt.Errorf("failed to query enrollments: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var enrollment db.Enrollment
		err := rows.Scan(&enrollment.EnrollmentID, &enrollment.UserID, &enrollment.CourseID, &enrollment.EnrolledAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan enrollment: %v", err)
		}
		enrollments = append(enrollments, enrollment)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %v", err)
	}
	return enrollments, nil
}

// GetAllSertifikasi retrieves all sertifikasi from the database
func GetAllSertifikasi() ([]db.Sertifikasi, error) {
	var sertifikasis []db.Sertifikasi
	conn, err := sql.Open("postgres", db.GetConnectionString())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}
	defer conn.Close()
	rows, err := conn.Query("SELECT sertifikasi_id, user_id, course_id, sertifikasi_date, sertifikasi_status FROM sertifikasi ORDER BY sertifikasi_id")
	if err != nil {
		return nil, fmt.Errorf("failed to query sertifikasi: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var sertifikasi db.Sertifikasi
		err := rows.Scan(&sertifikasi.SertifikasiID, &sertifikasi.UserID, &sertifikasi.CourseID, &sertifikasi.SertifikasiDate, &sertifikasi.SertifikasiStatus)
		if err != nil {
			return nil, fmt.Errorf("failed to scan sertifikasi: %v", err)
		}
		sertifikasis = append(sertifikasis, sertifikasi)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %v", err)
	}
	return sertifikasis, nil
}

// GetUserByID retrieves a single user by ID
func GetUserByID(id int) (*db.User, error) {
	var user db.User
	conn, err := sql.Open("postgres", db.GetConnectionString())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}
	defer conn.Close()
	row := conn.QueryRow("SELECT user_id, username, email FROM users WHERE user_id = $1", id)
	err = row.Scan(&user.UserID, &user.Username, &user.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to scan user: %v", err)
	}
	return &user, nil
}

// GetCourseByID retrieves a single course by ID
func GetCourseByID(id int) (*db.Course, error) {
	var course db.Course
	conn, err := sql.Open("postgres", db.GetConnectionString())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}
	defer conn.Close()
	row := conn.QueryRow("SELECT course_id, course_name, course_description, created_at FROM courses WHERE course_id = $1", id)
	err = row.Scan(&course.CourseID, &course.CourseName, &course.CourseDescription, &course.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("course with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to scan course: %v", err)
	}
	return &course, nil
}

// GetAllPolls retrieves all polls from the database
func GetAllPolls() ([]db.Poll, error) {
	var polls []db.Poll
	conn, err := sql.Open("postgres", db.GetConnectionString())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}
	defer conn.Close()
	rows, err := conn.Query("SELECT poll_id, poll_name, description, user_id, status, created_at FROM poll ORDER BY poll_id")
	if err != nil {
		return nil, fmt.Errorf("failed to query polls: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var poll db.Poll
		err := rows.Scan(&poll.PollID, &poll.PollName, &poll.Description, &poll.UserID, &poll.Status, &poll.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan poll: %v", err)
		}
		polls = append(polls, poll)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %v", err)
	}
	return polls, nil
}

// GetPollByID retrieves a single poll by ID
func GetPollByID(id int) (*db.Poll, error) {
	var poll db.Poll
	conn, err := sql.Open("postgres", db.GetConnectionString())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}
	defer conn.Close()
	row := conn.QueryRow("SELECT poll_id, poll_name, description, user_id, status, created_at FROM poll WHERE poll_id = $1", id)
	err = row.Scan(&poll.PollID, &poll.PollName, &poll.Description, &poll.UserID, &poll.Status, &poll.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("poll with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to scan poll: %v", err)
	}
	return &poll, nil
}
