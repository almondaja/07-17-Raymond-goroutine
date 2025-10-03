package concurrent

import (
	"fmt"
	"time"
)

// DBManager mengelola pool koneksi database
type DBManager struct {
	pool chan int // channel sebagai pool koneksi
}

// NewDBManager membuat DBManager dengan pool berkapasitas 5
func NewDBManager(size int) *DBManager {
	m := &DBManager{pool: make(chan int, size)}
	for i := 1; i <= size; i++ {
		m.pool <- i // isi pool dengan koneksi dummy
	}
	return m
}

// EksekusiQuery mengambil koneksi, menunggu 1 detik, lalu mengembalikan koneksi
func (m *DBManager) EksekusiQuery(query string, id int) {
	conn := <-m.pool
	fmt.Printf("Goroutine %d dapat koneksi %d, eksekusi query: %s\n", id, conn, query)
	time.Sleep(1 * time.Second)
	fmt.Printf("Goroutine %d selesai, koneksi %d dikembalikan\n", id, conn)
	m.pool <- conn
}
