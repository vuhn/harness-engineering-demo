// Command fga-load adds to OpenFGA the platform and tenant tuples the database
// implies. It only adds, and it is safe to repeat. It is an operator command,
// outside the permission model (docs/permissions-list.md).
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
)

func main() {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	out, err := run(ctx, *cfg)
	if err != nil {
		stop()
		log.Fatal(err)
	}
	fmt.Printf("loaded %d tuples: %d platform admins, %d tenants, %d memberships\n",
		out.Tuples, out.PlatformAdmins, out.Tenants, out.Memberships)
}
