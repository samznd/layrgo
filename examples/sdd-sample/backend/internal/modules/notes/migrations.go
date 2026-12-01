package notes

import "io/fs"

// MigrationFiles returns the module's migrations, rooted at the folder.
func MigrationFiles() fs.FS {
	sub, err := fs.Sub(migrations, "migrations")
	if err != nil {
		panic(err) // the embed pattern guarantees the folder exists
	}
	return sub
}
