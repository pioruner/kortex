package manager

import (
	"context"
	"log"
	"math/rand"
	"time"
)

type Measurement struct {
	DeviceID  string
	Timestamp time.Time
	Value     float64
}

type Worker struct {
	id     string
	ctx    context.Context
	cancel context.CancelFunc
	out    chan<- Measurement
}

func NewWorker(id string, out chan<- Measurement) *Worker {
	ctx, cancel := context.WithCancel(context.Background())
	return &Worker{id: id, ctx: ctx, cancel: cancel, out: out}
}

func (w *Worker) Start() {
	go func() {
		log.Printf("Worker %s started", w.id)
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-w.ctx.Done():
				log.Printf("Worker %s stopped", w.id)
				return
			case <-ticker.C:
				m := Measurement{
					DeviceID:  w.id,
					Timestamp: time.Now(),
					Value:     20 + rand.Float64()*5, // имитация показаний
				}
				w.out <- m
			}
		}
	}()
}

func (w *Worker) Stop() {
	w.cancel()
}
