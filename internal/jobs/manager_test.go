package jobs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rmirandasv/pdfwisp/internal/domain"
)

func waitFor(t *testing.T, m *Manager, id string, state State) Job {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		job, ok := m.Get(id)
		if ok && job.State == state {
			return job
		}
		time.Sleep(10 * time.Millisecond)
	}
	job, _ := m.Get(id)
	t.Fatalf("el trabajo %s no llegó al estado %s (estado actual: %s, error: %s)", id, state, job.State, job.Error)
	return job
}

func TestJobCompletes(t *testing.T) {
	m := NewManager(nil)
	id := m.Start("demo", func(ctx context.Context, report func(domain.Progress)) error {
		report(domain.Progress{Current: 1, Total: 1, Percent: 50})
		return nil
	})

	job := waitFor(t, m, id, StateDone)
	if job.Progress.Percent != 100 {
		t.Fatalf("progreso = %v", job.Progress.Percent)
	}
	if job.Error != "" {
		t.Fatalf("error inesperado: %s", job.Error)
	}
}

func TestJobFails(t *testing.T) {
	m := NewManager(nil)
	boom := errors.New("fallo controlado")
	id := m.Start("demo", func(ctx context.Context, report func(domain.Progress)) error {
		return boom
	})

	job := waitFor(t, m, id, StateFailed)
	if job.Error == "" {
		t.Fatal("se esperaba un mensaje de error")
	}
}

func TestJobCancel(t *testing.T) {
	m := NewManager(nil)
	started := make(chan struct{})
	id := m.Start("demo", func(ctx context.Context, report func(domain.Progress)) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})

	<-started
	if err := m.Cancel(id); err != nil {
		t.Fatalf("cancelar: %v", err)
	}

	waitFor(t, m, id, StateCancelled)
}

func TestNotifierReceivesUpdates(t *testing.T) {
	updates := make(chan Job, 10)
	m := NewManager(func(job Job) { updates <- job })

	id := m.Start("demo", func(ctx context.Context, report func(domain.Progress)) error {
		report(domain.Progress{Current: 1, Total: 2, Percent: 50})
		return nil
	})

	deadline := time.After(3 * time.Second)
	for {
		select {
		case job := <-updates:
			if job.ID == id && job.State == StateDone {
				return
			}
		case <-deadline:
			t.Fatal("no se recibieron las actualizaciones del trabajo")
		}
	}
}
