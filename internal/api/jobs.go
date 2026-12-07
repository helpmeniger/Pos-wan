package api

import (
	"context"
	"sync"
	"time"
)

// Job is a long running operation (diagnostic, external test, repair...).
type Job struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	Status   string    `json:"status"` // running, done, error
	Result   any       `json:"result,omitempty"`
	Error    string    `json:"error,omitempty"`
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished"`
}

type jobs struct {
	mu sync.Mutex
	m  map[string]*Job
}

func (j *jobs) start(kind string, fn func(ctx context.Context) (any, error)) *Job {
	job := &Job{ID: newToken()[:16], Kind: kind, Status: "running", Started: time.Now()}
	j.mu.Lock()
	if j.m == nil {
		j.m = map[string]*Job{}
	}
	for id, old := range j.m {
		if time.Since(old.Started) > 2*time.Hour {
			delete(j.m, id)
		}
	}
	j.m[job.ID] = job
	j.mu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		res, err := fn(ctx)
		j.mu.Lock()
		defer j.mu.Unlock()
		job.Finished = time.Now()
		job.Result = res
		if err != nil {
			job.Status, job.Error = "error", err.Error()
		} else {
			job.Status = "done"
		}
	}()
	return job
}

func (j *jobs) get(id string) *Job {
	j.mu.Lock()
	defer j.mu.Unlock()
	if job, ok := j.m[id]; ok {
		c := *job
		return &c
	}
	return nil
}

func (j *jobs) running(kind string) *Job {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, job := range j.m {
		if job.Kind == kind && job.Status == "running" {
			c := *job
			return &c
		}
	}
	return nil
}
