package aethersdk

import (
	"context"
	"encoding/json"
)

type Sent struct {
	Jobs []string `json:"jobs"`
}
type Communication struct{ c *Client }

func (s *Communication) Send(ctx context.Context, message any) (Sent, error) {
	var result Sent
	r, e := s.c.Call(ctx, "communication::send", message)
	if e != nil {
		return result, e
	}
	_ = json.Unmarshal(data(r), &result)
	return result, nil
}
func (s *Communication) Email(to ...string) *Email {
	return &Email{service: s, request: map[string]any{"type": "email", "to": to, "subject": ""}}
}
func (s *Communication) SMS(to ...string) *SMS {
	return &SMS{service: s, request: map[string]any{"type": "sms", "to": to, "text": ""}}
}

type Email struct {
	service *Communication
	request map[string]any
}

func (m *Email) Subject(v string) *Email                { m.request["subject"] = v; return m }
func (m *Email) Text(v string) *Email                   { m.request["text"] = v; return m }
func (m *Email) HTML(v string) *Email                   { m.request["html"] = v; return m }
func (m *Email) ReplyTo(v string) *Email                { m.request["reply_to"] = v; return m }
func (m *Email) Send(ctx context.Context) (Sent, error) { return m.service.Send(ctx, m.request) }

type SMS struct {
	service *Communication
	request map[string]any
}

func (m *SMS) Text(v string) *SMS                     { m.request["text"] = v; return m }
func (m *SMS) Send(ctx context.Context) (Sent, error) { return m.service.Send(ctx, m.request) }

type Enqueued struct {
	ID      string `json:"id"`
	Created bool   `json:"created"`
}
type Scheduler struct{ c *Client }

func (s *Scheduler) Enqueue(function string) *Job {
	return &Job{service: s, request: map[string]any{"function": function}}
}
func (s *Scheduler) Job(ctx context.Context, id string) (json.RawMessage, error) {
	r, e := s.c.Call(ctx, "scheduler::job", map[string]any{"id": id})
	if e != nil {
		return nil, e
	}
	return data(r), nil
}
func (s *Scheduler) CancelJob(ctx context.Context, id string) (bool, error) {
	r, e := s.c.Call(ctx, "scheduler::cancel_job", map[string]any{"id": id})
	if e != nil {
		return false, e
	}
	var x struct {
		Cancelled bool `json:"cancelled"`
	}
	_ = json.Unmarshal(data(r), &x)
	return x.Cancelled, nil
}
func (s *Scheduler) Register(name, function string) *Task {
	return &Task{service: s, request: map[string]any{"name": name, "function": function}}
}
func (s *Scheduler) Cancel(ctx context.Context, name string) (bool, error) {
	r, e := s.c.Call(ctx, "scheduler::cancel", map[string]any{"name": name})
	if e != nil {
		return false, e
	}
	var x struct {
		Removed bool `json:"removed"`
	}
	_ = json.Unmarshal(data(r), &x)
	return x.Removed, nil
}

type Job struct {
	service *Scheduler
	request map[string]any
}

func (j *Job) Payload(v any) *Job        { j.request["payload"] = v; return j }
func (j *Job) Delay(seconds uint64) *Job { j.request["delay_secs"] = seconds; return j }
func (j *Job) Queue(name string) *Job    { j.request["queue"] = name; return j }
func (j *Job) MaxAttempts(n uint32) *Job { j.request["max_attempts"] = n; return j }
func (j *Job) UniqueKey(key string) *Job { j.request["unique_key"] = key; return j }
func (j *Job) RunAs(user string) *Job    { j.request["run_as"] = user; return j }
func (j *Job) Send(ctx context.Context) (Enqueued, error) {
	var result Enqueued
	r, e := j.service.c.Call(ctx, "scheduler::enqueue", j.request)
	if e != nil {
		return result, e
	}
	e = json.Unmarshal(data(r), &result)
	return result, e
}

type Task struct {
	service *Scheduler
	request map[string]any
}

func (t *Task) Cron(v string) *Task     { t.request["cron"] = v; return t }
func (t *Task) Every(v string) *Task    { t.request["every"] = v; return t }
func (t *Task) Timezone(v string) *Task { t.request["timezone"] = v; return t }
func (t *Task) Payload(v any) *Task     { t.request["payload"] = v; return t }
func (t *Task) Queue(v string) *Task    { t.request["queue"] = v; return t }
func (t *Task) SkipMissed() *Task       { t.request["catch_up"] = "skip"; return t }
func (t *Task) Save(ctx context.Context) error {
	_, e := t.service.c.Call(ctx, "scheduler::register", t.request)
	return e
}
