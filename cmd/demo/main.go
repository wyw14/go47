package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go47/sample"
	"example.com/go47/sampler"
)

func main() {
	v := sample.LogEvent{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := sampler.Process(context.Background(), []sample.LogEvent{v}, func(got sample.LogEvent) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
