package sample

import "time"

type LogEvent struct {
	ID string
	State string
	Priority int
	Enabled bool
	Tags map[string]string
	UpdatedAt time.Time
}

func (e LogEvent) Clone() LogEvent {
	out := e
	out.Tags = e.Tags
	return out
}

func (e *LogEvent) AddTag(key, value string) {
	if e.Tags == nil { e.Tags = make(map[string]string) }
	e.Tags[key] = value
}
