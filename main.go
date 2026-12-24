// Copyright 2025-present. All rights reserved.
// This source code is licensed under the Apache 2.0 license found
// in the LICENSE file in the root directory of this source tree.

package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"feature-flags/ent"
	"feature-flags/ent/privacy"
	_ "feature-flags/ent/runtime"
	"feature-flags/ent/viewer"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		log.Fatalf("failed opening connection to sqlite: %v", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			log.Fatalf("failed closing client: %v", err)
		}
	}()

	ctx := context.Background()

	// Run the auto migration tool.
	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	if err := do(ctx, client); err != nil {
		log.Fatal(err)
	}
}

func do(ctx context.Context, client *ent.Client) error {
	// Expect operation to fail, because viewer-context
	// is missing (DenyIfNoViewer rule).
	if err := client.User.Create().Exec(ctx); !errors.Is(err, privacy.Deny) {
		return fmt.Errorf("expect operation to fail, but got %w", err)
	}
	fmt.Println("create without viewer: denied  (expected)")

	// Apply the same operation with "Admin" role.
	admin := viewer.NewContext(ctx, viewer.UserViewer{Role: viewer.Admin})
	if err := client.User.Create().Exec(admin); err != nil {
		return fmt.Errorf("expect operation to pass, but got %w", err)
	}
	fmt.Println("create with admin:     allowed (expected)")

	// Apply the same operation with "View" role.
	viewOnly := viewer.NewContext(ctx, viewer.UserViewer{Role: viewer.View})
	if err := client.User.Create().Exec(viewOnly); !errors.Is(err, privacy.Deny) {
		return fmt.Errorf("expect operation to fail, but got %w", err)
	}
	fmt.Println("create with view-only: denied  (expected)")

	// Allow all viewers to query users (AlwaysAllowRule).
	for _, c := range []context.Context{ctx, viewOnly, admin} {
		count := client.User.Query().CountX(c)
		fmt.Println("query count:", count)
	}

	// Bind a privacy decision to the context (bypass all other rules).
	allow := privacy.DecisionContext(ctx, privacy.Allow)
	if err := client.User.Create().Exec(allow); err != nil {
		return fmt.Errorf("expect operation to pass, but got %w", err)
	}
	fmt.Println("create with privacy.Allow: allowed (expected)")

	return nil
}
