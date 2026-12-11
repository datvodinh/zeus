package db

import (
	"fmt"
	"io/fs"
	"testing"

	"example.com/app/shared/common/tunnel"
)

func TestDeleteSchemaIsTheMigrationOfTheTombstones(t *testing.T) {
	t.Parallel()
	name := fmt.Sprintf("migrations/%05d_deleted_projects.sql", tunnel.DeleteSchema)
	if _, err := fs.Stat(Migrations, name); err != nil {
		t.Fatalf("tunnel.DeleteSchema is %d, and %s is not a migration: %v", tunnel.DeleteSchema, name, err)
	}
}
