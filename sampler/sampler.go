package sampler

import "time"

type Sampler struct {
	max, count int
	start      time.Time
	span       time.Duration
}

func New(max int, span time.Duration, start time.Time) *Sampler {
	return &Sampler{max: max, span: span, start: start}
}
func (s *Sampler) Keep(now time.Time) bool {
	if now.Sub(s.start) >= s.span {
		s.start = now
		s.count = 0
	}
	if s.count >= s.max {
		return false
	}
	s.count++
	return true
}
