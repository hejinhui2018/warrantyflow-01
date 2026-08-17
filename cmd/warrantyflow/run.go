package main

import (
	"context"
	"fmt"

	"github.com/hejinhui2018/warrantyflow-01/config"
)

func run(ctx context.Context, args []string) error {
	_ = ctx
	_ = args
	c := config.Default()
	fmt.Printf("warrantyflow listen=%s\n", c.Listen)
	return nil
}
