package main

import (
	"fmt"
	"os"
	"path/filepath"

	"go_i_guess/cmd"
	"go_i_guess/internal/storage"
)

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: unable to resolve working directory:", err)
		os.Exit(1)
	}

	store := storage.NewJSONStore(filepath.Join(cwd, "tasks.json"))
	app, err := cmd.NewApp(store)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	output, err := app.Run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	if output != "" {
		fmt.Println(output)
	}
}
