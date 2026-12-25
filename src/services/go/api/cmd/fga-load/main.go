// Command fga-load adds to OpenFGA the platform, tenant, folder and document
// tuples the database implies. It only adds, and it is safe to repeat. It is an operator command,
// outside the permission model (docs/permissions-list.md).
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run loads once, stopping early on SIGINT or SIGTERM.
func run() error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop) // a second signal ends the process at once
	out, err := load(ctx, *cfg)
	if err != nil {
		return err
	}
	fmt.Printf("loaded %d tuples: %d platform admins, %d tenants, %d memberships, %d folders and documents\n",
		out.Tuples, out.PlatformAdmins, out.Tenants, out.Memberships, out.Items)
	return nil
}
