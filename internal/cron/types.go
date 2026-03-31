package cron

import (
	"crypto/rand"
	"fmt"
)

type ScheduleKind string

const (
	ScheduleKindCron  ScheduleKind = "cron"
	ScheduleKindEvery ScheduleKind = "every"
	ScheduleKindAt    ScheduleKind = "at"
)

type Schedule struct {
	Kind    ScheduleKind `json:"kind"`
	Expr    string       `json:"expr"`
	EveryMs int64        `json:"everyMs"`
	AtMs    int64        `json:"atMs"`
}

type Payload struct {
	Message string `json:"message"`
	Deliver bool   `json:"deliver"`
	Channel string `json:"channel"`
	To      string `json:"to"`
}

type JobState struct {
	NextRunAtMs int64  `json:"nextRunAtMs"`
	LastRunAtMs int64  `json:"lastRunAtMs"`
	LastStatus  string `json:"lastStatus"`
	LastError   string `json:"lastError"`
}

type CronJob struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Enabled        bool     `json:"enabled"`
	Schedule       Schedule `json:"schedule"`
	Payload        Payload  `json:"payload"`
	State          JobState `json:"state"`
	DeleteAfterRun bool     `json:"deleteAfterRun"`
}

func NewCronJob(name string, schedule Schedule, payload Payload) CronJob {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return CronJob{
		ID:       fmt.Sprintf("%x", b),
		Name:     name,
		Enabled:  true,
		Schedule: schedule,
		Payload:  payload,
	}
}
