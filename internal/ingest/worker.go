package ingest

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/okello23/Gords/internal/db"
	"github.com/okello23/Gords/internal/fhir"
)

type Job struct {
	ID         string
	Message    string
	ReceivedAt time.Time
}

type Queue struct {
	ch      chan Job
	workers int
	repo    *db.PatientRepo
}

func NewQueue(workers int, repo *db.PatientRepo) *Queue {
	return &Queue{ch: make(chan Job, 4096), workers: workers, repo: repo}
}

func (q *Queue) Enqueue(j any) bool {
	if job, ok := j.(Job); ok {
		select {
		case q.ch <- job:
			return true
		default:
			return false
		}
	}
	return false
}

func (q *Queue) Start(ctx context.Context) {
	for i := 0; i < q.workers; i++ {
		go func(id int) {
			for {
				select {
				case <-ctx.Done():
					return
				case job := <-q.ch:
					p, err := fhir.HL7ToPatient(job.Message)
					if err != nil {
						log.Printf("[worker %d] HL7 parse error job %s: %v", id, job.ID, err)
						continue
					}
					if p.ID == "" {
						p.ID = uuid.New().String()
					}
					raw, _ := json.Marshal(p)
					ctx2, cancel := context.WithTimeout(ctx, 5*time.Second)
					defer cancel()
					name, gender, dob := fhir.ExtractSearchFields(p)
					if _, _, err := q.repo.InsertOrUpdate(ctx2, p.ID, raw, name, gender, dob); err != nil {
						log.Printf("[worker %d] DB insert error job %s: %v", id, job.ID, err)
					}
				}
			}
		}(i + 1)
	}
}
