package concurrent

import (
	"fmt"
	"time"
)

// ProsesSertifikasi menjalankan proses sertifikasi untuk user tertentu
func ProsesSertifikasi(userID int) {
	fmt.Printf("User %d mulai sertifikasi\n", userID)
	time.Sleep(500 * time.Millisecond)
	fmt.Printf("User %d selesai sertifikasi\n", userID)
}
