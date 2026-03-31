package cron

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	rcron "github.com/robfig/cron/v3"
)

type Store interface {
	Save(jobs []CronJob) error
	Load() ([]CronJob, error)
}

type MemoryStore struct {
	jobs []CronJob
	mu   sync.RWMutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{}
}

func (s *MemoryStore) Save(jobs []CronJob) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs = make([]CronJob, len(jobs))
	copy(s.jobs, jobs)
	return nil
}

func (s *MemoryStore) Load() ([]CronJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]CronJob, len(s.jobs))
	copy(result, s.jobs)
	return result, nil
}

type FileStore struct {
	path string
	mu   sync.RWMutex
}

func NewFileStore(path string) *FileStore {
	return &FileStore{path: path}
}

func (s *FileStore) Save(jobs []CronJob) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := json.MarshalIndent(jobs, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal jobs: %w", err)
	}
	if err := os.WriteFile(s.path, data, 0644); err != nil {
		return fmt.Errorf("write file: %w", err)
	}
	return nil
}

func (s *FileStore) Load() ([]CronJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read file: %w", err)
	}
	if len(data) == 0 {
		return nil, nil
	}
	var jobs []CronJob
	if err := json.Unmarshal(data, &jobs); err != nil {
		return nil, fmt.Errorf("unmarshal jobs: %w", err)
	}
	return jobs, nil
}

type Service struct {
	store    Store
	jobs     []CronJob
	mu       sync.RWMutex
	OnJob    func(job CronJob) (string, error)
	cron     *rcron.Cron
	entryMap map[string]rcron.EntryID
}

func NewService(store Store) *Service {
	return &Service{
		store:    store,
		entryMap: make(map[string]rcron.EntryID),
	}
}

func (s *Service) Start(ctx context.Context) error {
	if s.store != nil {
		if jobs, err := s.store.Load(); err != nil {
			log.Printf("[cron] warning: failed to load jobs: %v", err)
		} else if jobs != nil {
			s.jobs = jobs
		}
	}

	s.cron = rcron.New(rcron.WithSeconds())

	s.mu.Lock()
	for i := range s.jobs {
		if s.jobs[i].Enabled && s.jobs[i].Schedule.Kind == ScheduleKindCron {
			s.registerJob(&s.jobs[i])
		}
	}
	s.mu.Unlock()

	s.cron.Start()
	log.Printf("[cron] started with %d jobs", len(s.jobs))

	go s.tickLoop(ctx)

	go func() {
		<-ctx.Done()
		s.Stop()
	}()

	return nil
}

func (s *Service) registerJob(job *CronJob) {
	jobCopy := *job
	id, err := s.cron.AddFunc(job.Schedule.Expr, func() {
		s.executeJob(jobCopy)
	})
	if err != nil {
		log.Printf("[cron] failed to register job %s (%s): %v", job.Name, job.Schedule.Expr, err)
		return
	}
	s.entryMap[job.ID] = id
}

func (s *Service) executeJob(job CronJob) {
	log.Printf("[cron] executing job %s (%s)", job.Name, job.ID)

	if s.OnJob == nil {
		log.Printf("[cron] no OnJob handler set")
		return
	}

	result, err := s.OnJob(job)

	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.jobs {
		if s.jobs[i].ID == job.ID {
			s.jobs[i].State.LastRunAtMs = time.Now().UnixMilli()
			if err != nil {
				s.jobs[i].State.LastStatus = "error"
				s.jobs[i].State.LastError = err.Error()
				log.Printf("[cron] job %s error: %v", job.Name, err)
			} else {
				s.jobs[i].State.LastStatus = "ok"
				s.jobs[i].State.LastError = ""
				log.Printf("[cron] job %s result: %s", job.Name, truncate(result, 100))
			}

			if s.jobs[i].DeleteAfterRun {
				s.jobs = append(s.jobs[:i], s.jobs[i+1:]...)
			}
			break
		}
	}

	if s.store != nil {
		_ = s.store.Save(s.jobs)
	}
}

func (s *Service) tickLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			now := time.Now().UnixMilli()
			s.mu.Lock()
			for i := range s.jobs {
				job := &s.jobs[i]
				if !job.Enabled {
					continue
				}
				switch job.Schedule.Kind {
				case ScheduleKindEvery:
					if job.Schedule.EveryMs > 0 {
						nextRun := job.State.LastRunAtMs + job.Schedule.EveryMs
						if now >= nextRun {
							jobCopy := *job
							s.mu.Unlock()
							s.executeJob(jobCopy)
							s.mu.Lock()
						}
					}
				case ScheduleKindAt:
					if job.Schedule.AtMs > 0 && now >= job.Schedule.AtMs {
						jobCopy := *job
						job.Enabled = false
						s.mu.Unlock()
						s.executeJob(jobCopy)
						s.mu.Lock()
					}
				}
			}
			s.mu.Unlock()
		case <-ctx.Done():
			return
		}
	}
}

func (s *Service) Stop() {
	if s.cron != nil {
		s.cron.Stop()
	}
	log.Printf("[cron] stopped")
}

func (s *Service) AddJob(name string, schedule Schedule, payload Payload) (*CronJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	job := NewCronJob(name, schedule, payload)
	s.jobs = append(s.jobs, job)

	if job.Schedule.Kind == ScheduleKindCron && s.cron != nil {
		s.registerJob(&s.jobs[len(s.jobs)-1])
	}

	if s.store != nil {
		if err := s.store.Save(s.jobs); err != nil {
			return nil, fmt.Errorf("save jobs: %w", err)
		}
	}

	return &job, nil
}

func (s *Service) RemoveJob(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, job := range s.jobs {
		if job.ID == id {
			if entryID, ok := s.entryMap[id]; ok {
				s.cron.Remove(entryID)
				delete(s.entryMap, id)
			}
			s.jobs = append(s.jobs[:i], s.jobs[i+1:]...)
			if s.store != nil {
				_ = s.store.Save(s.jobs)
			}
			return true
		}
	}
	return false
}

func (s *Service) GetJob(id string) *CronJob {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i := range s.jobs {
		if s.jobs[i].ID == id {
			return &s.jobs[i]
		}
	}
	return nil
}

func (s *Service) ListJobs() []CronJob {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]CronJob, len(s.jobs))
	copy(result, s.jobs)
	return result
}

func (s *Service) UpdateJob(id string, name string, schedule Schedule, payload Payload) (*CronJob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.jobs {
		if s.jobs[i].ID == id {
			if oldEntryID, ok := s.entryMap[id]; ok {
				s.cron.Remove(oldEntryID)
				delete(s.entryMap, id)
			}

			s.jobs[i].Name = name
			s.jobs[i].Schedule = schedule
			s.jobs[i].Payload = payload

			if s.jobs[i].Schedule.Kind == ScheduleKindCron && s.cron != nil {
				s.registerJob(&s.jobs[i])
			}

			if s.store != nil {
				_ = s.store.Save(s.jobs)
			}
			return &s.jobs[i], true
		}
	}
	return nil, false
}

func (s *Service) EnableJob(id string, enabled bool) (*CronJob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.jobs {
		if s.jobs[i].ID == id {
			s.jobs[i].Enabled = enabled
			if s.store != nil {
				_ = s.store.Save(s.jobs)
			}
			return &s.jobs[i], true
		}
	}
	return nil, false
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func inferTimespec(spec string) (int64, error) {
	var everyMs int64
	switch spec {
	case "@yearly", "@annually":
		everyMs = 365 * 24 * 60 * 60 * 1000
	case "@monthly":
		everyMs = 30 * 24 * 60 * 60 * 1000
	case "@weekly":
		everyMs = 7 * 24 * 60 * 60 * 1000
	case "@daily", "@midnight":
		everyMs = 24 * 60 * 60 * 1000
	case "@hourly":
		everyMs = 60 * 60 * 1000
	default:
		return 0, fmt.Errorf("unknown schedule spec: %s", spec)
	}
	return everyMs, nil
}

func ParseNaturalSchedule(input string) (Schedule, error) {
	input = normalizeScheduleInput(input)

	if isCronExpression(input) {
		return Schedule{Kind: ScheduleKindCron, Expr: input}, nil
	}

	if everyMs, err := inferTimespec(input); err == nil {
		return Schedule{Kind: ScheduleKindEvery, EveryMs: everyMs}, nil
	}

	everyMs, err := parseEveryFormat(input)
	if err == nil {
		return Schedule{Kind: ScheduleKindEvery, EveryMs: everyMs}, nil
	}

	atMs, err := parseAtFormat(input)
	if err == nil {
		return Schedule{Kind: ScheduleKindAt, AtMs: atMs}, nil
	}

	return Schedule{}, fmt.Errorf("cannot parse schedule: %s", input)
}

func normalizeScheduleInput(input string) string {
	return input
}

func isCronExpression(input string) bool {
	if len(input) < 5 {
		return false
	}
	if input[0] == '@' {
		return false
	}
	return true
}

func parseEveryFormat(input string) (int64, error) {
	return 0, fmt.Errorf("not implemented")
}

func parseAtFormat(input string) (int64, error) {
	return 0, fmt.Errorf("not implemented")
}
