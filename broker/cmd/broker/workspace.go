package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"example.com/app/broker/internal/gateway/workspaces"
	"example.com/app/broker/internal/server"
)

// workspaceCommand runs `workspace list` or `workspace remove <id> -yes`, the operator's.
//
//nolint:gocritic // hugeParam: a command, called once
func workspaceCommand(ctx context.Context, cfg server.Config, args []string, logger *slog.Logger) error {
	if args[0] == "list" {
		out, err := workspaces.List(ctx, cfg)
		fmt.Print(out)
		return err
	}
	id, yes, wait, err := removeArgs(args[1:])
	if err != nil {
		return err
	}
	r, err := workspaces.Remove(ctx, cfg, id, yes, wait, logger)
	if err != nil {
		if len(r.Done) > 0 {
			fmt.Fprint(os.Stderr, r)
		}
		return err
	}
	fmt.Print(r)
	return nil
}

// removeArgs reads `workspace remove`'s arguments: the workspace's id, -yes and -wait, in any order (the flags
// usually come after the id, where the broker's own flags stop).
func removeArgs(args []string) (id string, yes bool, wait time.Duration, err error) {
	fs := flag.NewFlagSet("workspace remove", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&yes, "yes", false, "remove it: everything in it is deleted for good")
	fs.DurationVar(&wait, "wait", time.Minute, "how long the running broker has to close it")
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return "", false, 0, err
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		if id != "" {
			return "", false, 0, errors.New("one workspace at a time: broker workspace remove <id> -yes")
		}
		id, args = args[0], args[1:]
	}
	if id == "" {
		return "", false, 0, errors.New("name the workspace: broker workspace remove <id> -yes")
	}
	return id, yes, wait, nil
}
