package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"littleclaw/internal/config"
	"littleclaw/internal/session"
	"littleclaw/internal/tui"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	args := os.Args[1:]
	switch {
	case len(args) == 0 || args[0] == "chat":
		err = tui.Run(cfg, tui.Options{})
	case args[0] == "resume":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: littleclaw resume <session-id>")
			os.Exit(1)
		}
		err = tui.Run(cfg, tui.Options{ResumeID: args[1]})
	case args[0] == "sessions":
		err = listSessions(cfg)
	default:
		fmt.Fprintln(os.Stderr, "usage: littleclaw [chat|resume <session-id>|sessions]")
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "littleclaw: %v\n", err)
		os.Exit(1)
	}
}

func listSessions(cfg config.Config) error {
	store, err := session.NewStore(cfg.SessionDir)
	if err != nil {
		return err
	}
	sessions, err := store.List()
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tTITLE\tUPDATED\tMODEL")
	for _, sess := range sessions {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", sess.ID, sess.Title, sess.UpdatedAt.Format("2006-01-02 15:04"), sess.Model)
	}
	return w.Flush()
}
