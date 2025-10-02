package main

import (
	"time"

	"github.com/billLee3/jobdata/internal/museapi"
)

func main() {
	museClient := museapi.NewClient(5 * time.Second)
	cfg := &config{
		museapi: museClient,
	}
	startRepl(cfg)
}
