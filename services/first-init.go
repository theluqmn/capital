// one-shot CLI commands for setup and installer scripts
package services

import (
	"database/sql"
	"flag"
	"fmt"
	"io"
)

type CLIOptions struct {
	CreateAdmin bool
	Username string
	Password string
	DBPath string
}

// ParseCLI parses command-line flags without letting FlagSet exit silently.
func ParseCLI(args []string, stderr io.Writer) (CLIOptions, error) {
	fs := flag.NewFlagSet("capital", flag.ContinueOnError)
	fs.SetOutput(stderr)

	opts := CLIOptions{}
	fs.BoolVar(&opts.CreateAdmin, "create-admin", false, "create an admin account and exit")
	fs.StringVar(&opts.Username, "username", "", "admin username for -create-admin")
	fs.StringVar(&opts.Password, "password", "", "admin password for -create-admin")
	fs.StringVar(&opts.DBPath, "db", "./data/database.sqlite", "path to SQLite database")

	if err := fs.Parse(args); err != nil {
		return opts, err
	}

	return opts, nil
}

// one-shot CLI command for creating initial admin username and password
func RunCLI(db *sql.DB, opts CLIOptions, stdout io.Writer, stderr io.Writer) (handled bool, exitCode int) {
	if !opts.CreateAdmin {
		return false, 0
	}

	if opts.Username == "" || opts.Password == "" {
		fmt.Fprintln(stderr, "Error: both -username and -password are required with -create-admin")
		return true, 1
	}

	count, err := AdminCount(db)
	if err != nil {
		fmt.Fprintf(stderr, "Error checking existing admins: %v\n", err)
		return true, 1
	}
	if count > 0 {
		fmt.Fprintln(stderr, "Error: an admin account already exists; skipping first-admin creation")
		return true, 1
	}

	if err := AdminCreate(db, opts.Username, opts.Password); err != nil {
		fmt.Fprintf(stderr, "Error creating admin: %v\n", err)
		return true, 1
	}

	fmt.Fprintf(stdout, "Admin user %q created successfully.\n", opts.Username)
	return true, 0
}
