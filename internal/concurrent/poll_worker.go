package concurrent

import "fmt"

// PollJobWorker menerima jobs dari channel dan memprosesnya
func PollJobWorker(id int, jobs <-chan int) {
	for job := range jobs {
		fmt.Printf("Worker %d memproses job %d\n", id, job)
	}
}
