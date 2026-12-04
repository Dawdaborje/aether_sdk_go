package aethersdk

import (
	"context"
	"encoding/json"
	"fmt"
)

const (
	DefaultParallelMaxBytes = 48000
	MaxParallelChunks       = 10000
)

func PlanChunks(items []any, maxItems, maxBytes, overhead int) ([]int, error) {
	if maxItems == 0 {
		return nil, MessageError("a chunk holds at least one item")
	}
	budget := maxBytes - overhead
	if budget < 0 {
		budget = 0
	}
	ends := []int{}
	count, size, end := 0, 0, 0
	if overhead > maxBytes && len(items) > 0 {
		return nil, MessageError("an item is larger than the chunk size limit")
	}
	for _, item := range items {
		b, e := json.Marshal(item)
		if e != nil {
			return nil, &Error{Kind: KindJSON, Message: e.Error()}
		}
		n := len(b) + 1
		if n > budget {
			return nil, MessageError("an item is larger than the chunk size limit")
		}
		if count > 0 && (count >= maxItems || size+n > budget) {
			ends = append(ends, end)
			count, size = 0, 0
		}
		count++
		size += n
		end++
	}
	if count > 0 {
		ends = append(ends, end)
	}
	return ends, nil
}

type Chunk struct {
	Group  string `json:"group"`
	Index  uint32 `json:"index"`
	Count  uint32 `json:"count"`
	Items  []any  `json:"items"`
	Shared any    `json:"shared"`
}
type JobRef struct {
	Index uint32 `json:"index"`
	ID    string `json:"id"`
}
type Launched struct {
	Group       string   `json:"group"`
	Jobs        []JobRef `json:"jobs"`
	NewlyQueued uint32   `json:"newly_queued"`
}
type Parallel struct{ c *Client }

func (s *Parallel) FanOut(function string) *FanOut {
	return &FanOut{service: s, function: function, maxItems: 200, maxBytes: DefaultParallelMaxBytes}
}

type FanOut struct {
	service                *Parallel
	function, group, queue string
	maxAttempts            *uint32
	delay                  *uint64
	shared                 any
	maxItems, maxBytes     int
}

func (f *FanOut) Group(v string) *FanOut       { f.group = v; return f }
func (f *FanOut) Queue(v string) *FanOut       { f.queue = v; return f }
func (f *FanOut) MaxAttempts(v uint32) *FanOut { f.maxAttempts = &v; return f }
func (f *FanOut) Delay(seconds uint64) *FanOut { f.delay = &seconds; return f }
func (f *FanOut) Shared(v any) *FanOut         { f.shared = v; return f }
func (f *FanOut) ChunkSize(v int) *FanOut      { f.maxItems = v; return f }
func (f *FanOut) MaxBytes(v int) *FanOut {
	if v > 60000 {
		v = 60000
	}
	f.maxBytes = v
	return f
}
func (f *FanOut) Send(ctx context.Context, items []any) (Launched, error) {
	if f.group == "" {
		return Launched{}, MessageError(`name the group: FanOut(...).Group("...")`)
	}
	if len(items) == 0 {
		return Launched{}, MessageError("there is nothing to fan out")
	}
	shared := f.shared
	if shared == nil {
		shared = json.RawMessage("null")
	}
	overheadBytes, _ := json.Marshal(map[string]any{"group": f.group, "index": 0, "count": MaxParallelChunks, "items": []any{}, "shared": shared})
	ends, e := PlanChunks(items, f.maxItems, f.maxBytes, len(overheadBytes))
	if e != nil {
		return Launched{}, e
	}
	if len(ends) > MaxParallelChunks {
		return Launched{}, MessageError("too many chunks; use a larger chunk size")
	}
	requests := make([]map[string]any, 0, len(ends))
	start := 0
	for i, end := range ends {
		p := map[string]any{"function": f.function, "payload": Chunk{Group: f.group, Index: uint32(i), Count: uint32(len(ends)), Items: append([]any(nil), items[start:end]...), Shared: shared}, "unique_key": fmt.Sprintf("%s:%d", f.group, i)}
		start = end
		if f.queue != "" {
			p["queue"] = f.queue
		}
		if f.maxAttempts != nil {
			p["max_attempts"] = *f.maxAttempts
		}
		if f.delay != nil {
			p["delay_secs"] = *f.delay
		}
		requests = append(requests, p)
	}
	r, e := f.service.c.Call(ctx, "scheduler::enqueue_many", map[string]any{"jobs": requests})
	if e == nil {
		var x struct {
			Jobs []struct {
				ID      string `json:"id"`
				Created *bool  `json:"created"`
			} `json:"jobs"`
		}
		_ = json.Unmarshal(data(r), &x)
		if len(x.Jobs) != len(requests) {
			return Launched{}, MessageError(fmt.Sprintf("the kernel queued %d of %d chunks", len(x.Jobs), len(requests)))
		}
		out := Launched{Group: f.group}
		for i, j := range x.Jobs {
			created := j.Created == nil || *j.Created
			if created {
				out.NewlyQueued++
			}
			out.Jobs = append(out.Jobs, JobRef{Index: uint32(i), ID: j.ID})
		}
		return out, nil
	}
	ke, ok := e.(*Error)
	if !ok || ke.Kind != KindUnknownCommand {
		return Launched{}, MessageError(fmt.Sprintf("the %d chunks could not be queued: %v", len(requests), e))
	}
	out := Launched{Group: f.group}
	for i, p := range requests {
		reply, err := f.service.c.Call(ctx, "scheduler::enqueue", p)
		if err != nil {
			return Launched{}, MessageError(fmt.Sprintf("chunk %d of %d could not be queued (%d were): %v", i, len(requests), out.NewlyQueued, err))
		}
		var j struct {
			ID      string `json:"id"`
			Created *bool  `json:"created"`
		}
		_ = json.Unmarshal(data(reply), &j)
		if j.Created == nil || *j.Created {
			out.NewlyQueued++
		}
		out.Jobs = append(out.Jobs, JobRef{Index: uint32(i), ID: j.ID})
	}
	return out, nil
}

type ChunkFailure struct {
	Index uint32 `json:"index"`
	Error string `json:"error"`
}
type Progress struct {
	Total, Queued, Running, Succeeded, Failed, Cancelled, Missing uint32
	Errors                                                        []ChunkFailure `json:"errors"`
}

func (p Progress) IsFinished() bool { return p.Queued == 0 && p.Running == 0 }
func (p Progress) AllSucceeded() bool {
	return p.IsFinished() && p.Failed == 0 && p.Cancelled == 0 && p.Missing == 0
}
func (p Progress) FailedIndexes() []uint32 {
	out := make([]uint32, 0, len(p.Errors))
	for _, e := range p.Errors {
		out = append(out, e.Index)
	}
	return out
}
func (s *Parallel) Progress(ctx context.Context, jobs []JobRef) (Progress, error) {
	p := Progress{Total: uint32(len(jobs))}
	for _, j := range jobs {
		r, e := s.c.Scheduler.Job(ctx, j.ID)
		if e != nil {
			return p, e
		}
		if len(r) == 0 || string(r) == "null" {
			p.Missing++
			continue
		}
		var st struct {
			State     string `json:"state"`
			LastError string `json:"last_error"`
		}
		_ = json.Unmarshal(r, &st)
		switch st.State {
		case "queued":
			p.Queued++
		case "running":
			p.Running++
		case "succeeded":
			p.Succeeded++
		case "cancelled":
			p.Cancelled++
		default:
			p.Failed++
			if st.LastError == "" {
				st.LastError = "failed"
			}
			p.Errors = append(p.Errors, ChunkFailure{j.Index, st.LastError})
		}
	}
	return p, nil
}
func (s *Parallel) Join(function string, launched Launched) *JoinBuilder {
	return &JoinBuilder{service: s, function: function, launched: launched, every: 10, giveUp: 8640}
}

type JoinBuilder struct {
	service  *Parallel
	function string
	launched Launched
	every    uint64
	giveUp   uint32
	payload  any
	queue    string
}

func (j *JoinBuilder) Every(seconds uint64) *JoinBuilder {
	if seconds < 5 {
		seconds = 5
	}
	j.every = seconds
	return j
}
func (j *JoinBuilder) GiveUpAfter(n uint32) *JoinBuilder {
	if n == 0 {
		n = 1
	}
	j.giveUp = n
	return j
}
func (j *JoinBuilder) Payload(v any) *JoinBuilder  { j.payload = v; return j }
func (j *JoinBuilder) Queue(v string) *JoinBuilder { j.queue = v; return j }

type Join struct {
	Function     string   `json:"function"`
	Group        string   `json:"group"`
	Jobs         []JobRef `json:"jobs"`
	EverySeconds uint64   `json:"every_secs"`
	ChecksLeft   uint32   `json:"checks_left"`
	Then         any      `json:"then"`
	Queue        *string  `json:"queue"`
}

func (j *JoinBuilder) Send(ctx context.Context) error {
	v := j.payload
	if v == nil {
		v = json.RawMessage("null")
	}
	var q *string
	if j.queue != "" {
		q = &j.queue
	}
	input := Join{j.function, j.launched.Group, j.launched.Jobs, j.every, j.giveUp, v, q}
	job := j.service.c.Scheduler.Enqueue(j.function).Payload(input).Delay(j.every).UniqueKey(fmt.Sprintf("%s:join:%d", j.launched.Group, j.giveUp))
	if q != nil {
		job.Queue(*q)
	}
	_, e := job.Send(ctx)
	return e
}

type PollKind string

const (
	PollWaiting  PollKind = "waiting"
	PollFinished PollKind = "finished"
	PollGaveUp   PollKind = "gave_up"
)

type PollResult struct {
	Kind     PollKind
	Progress Progress
}

func (j Join) Poll(ctx context.Context, c *Client) (PollResult, error) {
	p, e := c.Parallel.Progress(ctx, j.Jobs)
	if e != nil {
		return PollResult{}, e
	}
	if p.IsFinished() {
		return PollResult{Kind: PollFinished, Progress: p}, nil
	}
	if j.ChecksLeft <= 1 {
		return PollResult{Kind: PollGaveUp, Progress: p}, nil
	}
	next := j
	next.ChecksLeft--
	job := c.Scheduler.Enqueue(j.Function).Payload(next).Delay(j.EverySeconds).UniqueKey(fmt.Sprintf("%s:join:%d", j.Group, next.ChecksLeft))
	if j.Queue != nil {
		job.Queue(*j.Queue)
	}
	_, e = job.Send(ctx)
	return PollResult{Kind: PollWaiting}, e
}
