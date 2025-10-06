package manager

import (
	"context"
	"log"
	"sync"
)

type Manager struct {
	mu       sync.Mutex
	workers  map[string]*Worker
	out      chan Measurement
	ctx      context.Context
	cancel   context.CancelFunc
	isActive bool
}

func NewManager() *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	return &Manager{
		workers: make(map[string]*Worker),
		out:     make(chan Measurement, 100),
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (m *Manager) Start() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.isActive {
		log.Println("Manager already running")
		return
	}
	m.isActive = true

	// добавим пару фиктивных устройств
	for _, id := range []string{"dev1", "dev2"} {
		w := NewWorker(id, m.out)
		m.workers[id] = w
		w.Start()
	}
	log.Println("Manager started")
}

func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.isActive {
		return
	}
	for _, w := range m.workers {
		w.Stop()
	}
	m.workers = make(map[string]*Worker)
	m.isActive = false
	log.Println("Manager stopped")
}

func (m *Manager) Restart() {
	m.Stop()
	m.Start()
}

func (m *Manager) Stream(ctx context.Context, ch chan<- Measurement) {
	for {
		select {
		case <-ctx.Done():
			return
		case m := <-m.out:
			ch <- m
		}
	}
}
