package sampler

import (
	"time"
	"example.com/go47/counter"
)

func Expire(store *counter.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
