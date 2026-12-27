// Package jobs gestiona las operaciones largas de la aplicación.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/rmirandasv/pdfwisp/internal/domain"
)

// State es el estado de un trabajo.
type State string

const (
	StateQueued    State = "queued"
	StateRunning   State = "running"
	StateDone      State = "done"
	StateFailed    State = "failed"
	StateCancelled State = "cancelled"
)

// Job describe una operación en curso o finalizada.
type Job struct {
	ID         string          `json:"id"`
	Kind       string          `json:"kind"`
	State      State           `json:"state"`
	Progress   domain.Progress `json:"progress"`
	Error      string          `json:"error,omitempty"`
	StartedAt  time.Time       `json:"startedAt"`
	FinishedAt time.Time       `json:"finishedAt,omitempty"`
}

// Notifier recibe los cambios de estado de un trabajo.
type Notifier func(Job)

// progressInterval limita la frecuencia de las notificaciones de progreso.
const progressInterval = 100 * time.Millisecond

type entry struct {
	job      Job
	cancel   context.CancelFunc
	lastSent time.Time
}

// Manager registra y supervisa los trabajos en curso.
type Manager struct {
	mu      sync.Mutex
	entries map[string]*entry
	order   []string
	seq     int
	notify  Notifier
}

// NewManager crea un gestor. El notificador puede ser nil.
func NewManager(notify Notifier) *Manager {
	return &Manager{entries: map[string]*entry{}, notify: notify}
}

// SetNotifier registra el notificador de eventos (se usa cuando la
// aplicación se crea después del gestor).
func (m *Manager) SetNotifier(notify Notifier) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.notify = notify
}

// Start lanza una operación en segundo plano y devuelve el identificador.
func (m *Manager) Start(kind string, fn func(ctx context.Context, report func(domain.Progress)) error) string {
	m.mu.Lock()
	m.seq++
	id := fmt.Sprintf("job-%d", m.seq)
	ctx, cancel := context.WithCancel(context.Background())

	e := &entry{
		job: Job{
			ID:       id,
			Kind:     kind,
			State:    StateQueued,
			Progress: domain.Progress{JobID: id, Kind: kind},
		},
		cancel: cancel,
	}
	m.entries[id] = e
	m.order = append(m.order, id)
	m.mu.Unlock()

	m.emit(id)

	go func() {
		m.transition(id, StateRunning, "")

		report := func(p domain.Progress) {
			p.JobID = id
			p.Kind = kind
			m.report(id, p)
		}

		err := fn(ctx, report)
		cancel()

		switch {
		case err == nil:
			m.transition(id, StateDone, "")
		case errors.Is(err, domain.ErrCancelled) || errors.Is(err, context.Canceled):
			m.transition(id, StateCancelled, "operación cancelada")
		default:
			m.transition(id, StateFailed, err.Error())
		}
	}()

	return id
}

// Cancel cancela un trabajo en curso.
func (m *Manager) Cancel(id string) error {
	m.mu.Lock()
	e, ok := m.entries[id]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("%w: el trabajo %s no existe", domain.ErrInvalidRequest, id)
	}
	state := e.job.State
	cancel := e.cancel
	m.mu.Unlock()

	if state == StateDone || state == StateFailed || state == StateCancelled {
		return fmt.Errorf("%w: el trabajo %s ya terminó", domain.ErrInvalidRequest, id)
	}
	cancel()
	return nil
}

// Get devuelve una copia del trabajo.
func (m *Manager) Get(id string) (Job, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.entries[id]
	if !ok {
		return Job{}, false
	}
	return e.job, true
}

// List devuelve los trabajos en orden de creación.
func (m *Manager) List() []Job {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := make([]Job, 0, len(m.order))
	for _, id := range m.order {
		if e, ok := m.entries[id]; ok {
			out = append(out, e.job)
		}
	}
	return out
}

func (m *Manager) transition(id string, state State, errMsg string) {
	m.mu.Lock()
	e, ok := m.entries[id]
	if !ok {
		m.mu.Unlock()
		return
	}
	e.job.State = state
	e.job.Error = errMsg
	if state == StateDone || state == StateFailed || state == StateCancelled {
		e.job.FinishedAt = time.Now()
		if state == StateDone {
			e.job.Progress.Percent = 100
		}
	}
	job := e.job
	m.mu.Unlock()

	m.notifyJob(job)
}

func (m *Manager) report(id string, p domain.Progress) {
	m.mu.Lock()
	e, ok := m.entries[id]
	if !ok {
		m.mu.Unlock()
		return
	}
	e.job.Progress = p

	now := time.Now()
	if now.Sub(e.lastSent) < progressInterval && p.Percent < 100 {
		m.mu.Unlock()
		return
	}
	e.lastSent = now
	job := e.job
	m.mu.Unlock()

	m.notifyJob(job)
}

func (m *Manager) emit(id string) {
	m.mu.Lock()
	e, ok := m.entries[id]
	if !ok {
		m.mu.Unlock()
		return
	}
	job := e.job
	m.mu.Unlock()
	m.notifyJob(job)
}

func (m *Manager) notifyJob(job Job) {
	m.mu.Lock()
	notify := m.notify
	m.mu.Unlock()
	if notify != nil {
		notify(job)
	}
}
