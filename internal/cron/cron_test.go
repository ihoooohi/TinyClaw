package cron

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewCronJob(t *testing.T) {
	job := NewCronJob("test", Schedule{Kind: ScheduleKindCron, Expr: "0 * * * *"}, Payload{Message: "hello"})
	if job.ID == "" {
		t.Error("job ID should not be empty")
	}
	if job.Name != "test" {
		t.Errorf("name = %q, want test", job.Name)
	}
	if !job.Enabled {
		t.Error("job should be enabled by default")
	}
	if job.Payload.Message != "hello" {
		t.Errorf("message = %q, want hello", job.Payload.Message)
	}
}

func TestScheduleKind(t *testing.T) {
	if ScheduleKindCron != "cron" {
		t.Errorf("ScheduleKindCron = %q, want cron", ScheduleKindCron)
	}
	if ScheduleKindEvery != "every" {
		t.Errorf("ScheduleKindEvery = %q, want every", ScheduleKindEvery)
	}
	if ScheduleKindAt != "at" {
		t.Errorf("ScheduleKindAt = %q, want at", ScheduleKindAt)
	}
}

func TestMemoryStore(t *testing.T) {
	store := NewMemoryStore()

	jobs := []CronJob{
		NewCronJob("job1", Schedule{Kind: ScheduleKindEvery, EveryMs: 60000}, Payload{Message: "tick"}),
		NewCronJob("job2", Schedule{Kind: ScheduleKindCron, Expr: "0 * * * *"}, Payload{Message: "cron"}),
	}

	if err := store.Save(jobs); err != nil {
		t.Fatalf("Save error: %v", err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if len(loaded) != 2 {
		t.Fatalf("len(loaded) = %d, want 2", len(loaded))
	}
	if loaded[0].Name != "job1" {
		t.Errorf("loaded[0].name = %q, want job1", loaded[0].Name)
	}
}

func TestFileStore(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewFileStore(filepath.Join(tmpDir, "jobs.json"))

	jobs := []CronJob{
		NewCronJob("job1", Schedule{Kind: ScheduleKindEvery, EveryMs: 60000}, Payload{Message: "tick"}),
		NewCronJob("job2", Schedule{Kind: ScheduleKindCron, Expr: "0 * * * *"}, Payload{Message: "cron"}),
	}

	if err := store.Save(jobs); err != nil {
		t.Fatalf("Save error: %v", err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if len(loaded) != 2 {
		t.Fatalf("len(loaded) = %d, want 2", len(loaded))
	}
	if loaded[0].Name != "job1" {
		t.Errorf("loaded[0].name = %q, want job1", loaded[0].Name)
	}
}

func TestFileStore_NotExist(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewFileStore(filepath.Join(tmpDir, "nonexistent.json"))

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if loaded != nil {
		t.Errorf("loaded = %v, want nil", loaded)
	}
}

func TestService_AddAndListJobs(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewFileStore(filepath.Join(tmpDir, "jobs.json"))
	s := NewService(store)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := s.Start(ctx); err != nil {
		t.Fatalf("Start error: %v", err)
	}

	job, err := s.AddJob("job1", Schedule{Kind: ScheduleKindEvery, EveryMs: 60000}, Payload{Message: "tick"})
	if err != nil {
		t.Fatalf("AddJob error: %v", err)
	}
	if job.Name != "job1" {
		t.Errorf("name = %q, want job1", job.Name)
	}

	jobs := s.ListJobs()
	if len(jobs) != 1 {
		t.Fatalf("len(jobs) = %d, want 1", len(jobs))
	}
	if jobs[0].Name != "job1" {
		t.Errorf("jobs[0].name = %q, want job1", jobs[0].Name)
	}

	s.Stop()
}

func TestService_RemoveJob(t *testing.T) {
	tmpDir := t.TempDir()
	s := NewService(NewFileStore(filepath.Join(tmpDir, "jobs.json")))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_ = s.Start(ctx)

	job, _ := s.AddJob("rm-test", Schedule{Kind: ScheduleKindEvery, EveryMs: 1000}, Payload{Message: "x"})

	if !s.RemoveJob(job.ID) {
		t.Error("RemoveJob returned false")
	}
	if len(s.ListJobs()) != 0 {
		t.Error("job not removed")
	}

	if s.RemoveJob("nonexistent") {
		t.Error("RemoveJob should return false for nonexistent")
	}

	s.Stop()
}

func TestService_GetJob(t *testing.T) {
	tmpDir := t.TempDir()
	s := NewService(NewFileStore(filepath.Join(tmpDir, "jobs.json")))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_ = s.Start(ctx)

	job, _ := s.AddJob("get-test", Schedule{Kind: ScheduleKindEvery, EveryMs: 1000}, Payload{Message: "x"})

	found := s.GetJob(job.ID)
	if found == nil {
		t.Error("GetJob returned nil")
	}
	if found.Name != "get-test" {
		t.Errorf("found.Name = %q, want get-test", found.Name)
	}

	notFound := s.GetJob("nonexistent")
	if notFound != nil {
		t.Error("GetJob should return nil for nonexistent")
	}

	s.Stop()
}

func TestService_UpdateJob(t *testing.T) {
	tmpDir := t.TempDir()
	s := NewService(NewFileStore(filepath.Join(tmpDir, "jobs.json")))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_ = s.Start(ctx)

	job, _ := s.AddJob("update-test", Schedule{Kind: ScheduleKindEvery, EveryMs: 1000}, Payload{Message: "x"})

	updated, ok := s.UpdateJob(job.ID, "updated-name", Schedule{Kind: ScheduleKindCron, Expr: "0 * * * *"}, Payload{Message: "y"})
	if !ok {
		t.Fatal("UpdateJob returned false")
	}
	if updated.Name != "updated-name" {
		t.Errorf("updated.Name = %q, want updated-name", updated.Name)
	}
	if updated.Schedule.Kind != ScheduleKindCron {
		t.Errorf("updated.Schedule.Kind = %q, want cron", updated.Schedule.Kind)
	}

	s.Stop()
}

func TestService_EnableJob(t *testing.T) {
	tmpDir := t.TempDir()
	s := NewService(NewFileStore(filepath.Join(tmpDir, "jobs.json")))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_ = s.Start(ctx)

	job, _ := s.AddJob("toggle", Schedule{Kind: ScheduleKindEvery, EveryMs: 1000}, Payload{Message: "x"})

	updated, ok := s.EnableJob(job.ID, false)
	if !ok {
		t.Fatal("EnableJob returned false")
	}
	if updated.Enabled {
		t.Error("job should be disabled")
	}

	updated, ok = s.EnableJob(job.ID, true)
	if !ok {
		t.Fatal("EnableJob returned false")
	}
	if !updated.Enabled {
		t.Error("job should be enabled")
	}

	s.Stop()
}

func TestInferTimespec(t *testing.T) {
	tests := []struct {
		spec    string
		wantMs  int64
		wantErr bool
	}{
		{"@yearly", 365 * 24 * 60 * 60 * 1000, false},
		{"@annually", 365 * 24 * 60 * 60 * 1000, false},
		{"@monthly", 30 * 24 * 60 * 60 * 1000, false},
		{"@weekly", 7 * 24 * 60 * 60 * 1000, false},
		{"@daily", 24 * 60 * 60 * 1000, false},
		{"@midnight", 24 * 60 * 60 * 1000, false},
		{"@hourly", 60 * 60 * 1000, false},
		{"@invalid", 0, true},
	}

	for _, tt := range tests {
		result, err := inferTimespec(tt.spec)
		if tt.wantErr {
			if err == nil {
				t.Errorf("inferTimespec(%q) expected error", tt.spec)
			}
		} else {
			if err != nil {
				t.Errorf("inferTimespec(%q) unexpected error: %v", tt.spec, err)
			}
			if result != tt.wantMs {
				t.Errorf("inferTimespec(%q) = %d, want %d", tt.spec, result, tt.wantMs)
			}
		}
	}
}

func TestParseNaturalSchedule(t *testing.T) {
	tests := []struct {
		input    string
		wantKind ScheduleKind
	}{
		{"0 * * * *", ScheduleKindCron},
		{"@daily", ScheduleKindEvery},
		{"@hourly", ScheduleKindEvery},
	}

	for _, tt := range tests {
		schedule, err := ParseNaturalSchedule(tt.input)
		if err != nil {
			t.Errorf("ParseNaturalSchedule(%q) error: %v", tt.input, err)
			continue
		}
		if schedule.Kind != tt.wantKind {
			t.Errorf("ParseNaturalSchedule(%q).Kind = %q, want %q", tt.input, schedule.Kind, tt.wantKind)
		}
	}
}

func TestService_ExecuteJob(t *testing.T) {
	tmpDir := t.TempDir()
	s := NewService(NewFileStore(filepath.Join(tmpDir, "jobs.json")))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	executed := make(chan bool, 1)
	s.OnJob = func(job CronJob) (string, error) {
		select {
		case executed <- true:
		default:
		}
		return "executed", nil
	}

	_ = s.Start(ctx)

	job, _ := s.AddJob("exec-test", Schedule{Kind: ScheduleKindEvery, EveryMs: 100}, Payload{Message: "x"})

	select {
	case <-executed:
	case <-time.After(2 * time.Second):
		t.Error("job was not executed within timeout")
	}

	s.Stop()

	found := s.GetJob(job.ID)
	if found == nil || found.State.LastStatus != "ok" {
		t.Error("job state not updated correctly")
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input    string
		maxLen   int
		expected string
	}{
		{"hello", 10, "hello"},
		{"hello world", 5, "hello..."},
		{"hi", 10, "hi"},
	}

	for _, tt := range tests {
		result := truncate(tt.input, tt.maxLen)
		if result != tt.expected {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, result, tt.expected)
		}
	}
}

func TestFileStore_Persistence(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := filepath.Join(tmpDir, "jobs.json")

	s1 := NewService(NewFileStore(storePath))
	ctx, _ := context.WithCancel(context.Background())
	_ = s1.Start(ctx)

	_, _ = s1.AddJob("persist-test", Schedule{Kind: ScheduleKindEvery, EveryMs: 60000}, Payload{Message: "x"})
	s1.Stop()

	s2 := NewService(NewFileStore(storePath))
	ctx2, _ := context.WithCancel(context.Background())
	_ = s2.Start(ctx2)

	jobs := s2.ListJobs()
	if len(jobs) != 1 {
		t.Fatalf("len(jobs) = %d, want 1", len(jobs))
	}
	if jobs[0].Name != "persist-test" {
		t.Errorf("jobs[0].Name = %q, want persist-test", jobs[0].Name)
	}

	s2.Stop()

	if _, err := os.Stat(storePath); err != nil {
		t.Errorf("store file should exist: %v", err)
	}
}
