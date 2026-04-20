package app

import (
	"log"
	"time"

	"github.com/wafley/client-ping/internal/model"
	"github.com/wafley/client-ping/internal/service"
)

type NotionClient interface {
    SendToNotion(model.ContactEntry) error
}

type Dispatcher struct {
    notionSvc NotionClient
    JobQueue  chan model.ContactEntry
}

func NewDispatcher(svc *service.NotionService) *Dispatcher {
	return &Dispatcher{
		notionSvc: svc,
		JobQueue:  make(chan model.ContactEntry, 100), // Buffer 100 tasks
	}
}

func (d *Dispatcher) Run() {
	// Running 3 workers concurrently
	for i := 1; i <= 3; i++ {
		go func(workerID int) {
			log.Printf("Worker #%d started\n", workerID)
			for job := range d.JobQueue {
				log.Printf("Worker #%d processing message from: %s\n", workerID, job.Email)
				
				err := d.notionSvc.SendToNotion(job)
				if err != nil {
					log.Printf("Worker #%d ERROR: %v\n", workerID, err)
				} else {
					log.Printf("Worker #%d SUCCESS: Entry synced to Notion\n", workerID)
				}

				// Give a 350ms pause to avoid hitting the Notion limit (3 req/sec)
				time.Sleep(350 * time.Millisecond)
			}
		}(i)
	}
}