package app

import (
	"fmt"
	"os"
	"text/tabwriter"

	"littleclaw/internal/config"
	"littleclaw/internal/session"
	"littleclaw/internal/tui"
)

func Run(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	switch {
	case len(args) == 0 || args[0] == "chat":
		return tui.Run(cfg, tui.Options{})
	case args[0] == "resume":
		if len(args) < 2 {
			return fmt.Errorf("usage: claw resume <session-id>")
		}
		return tui.Run(cfg, tui.Options{ResumeID: args[1]})
	case args[0] == "sessions":
		return listSessions(cfg)
	default:
		return fmt.Errorf("usage: claw [chat|resume <session-id>|sessions]")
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
