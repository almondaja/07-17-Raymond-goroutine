package concurrent

import (
	"context"
	"fmt"
	"time"
)

type CtxKey string

// FetchRiwayatKursus mengambil riwayat kursus dengan context timeout
func FetchRiwayatKursus(ctx context.Context) error {
	userID := ctx.Value(CtxKey("UserID"))
	fmt.Printf("Ambil riwayat kursus untuk UserID: %v\n", userID)
	select {
	case <-ctx.Done():
		fmt.Println("Gagal ambil riwayat kursus: timeout!")
		return fmt.Errorf("timeout: %w", ctx.Err())
	case <-time.After(1200 * time.Millisecond):
		fmt.Println("Riwayat kursus berhasil diambil untuk UserID:", userID)
		return nil
	}
}
