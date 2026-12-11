package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/session"
)

var sessionCmd = &cobra.Command{
	Use:   "session",
	Short: "Inspect persisted coding sessions",
}

var sessionListCmd = &cobra.Command{
	Use:   "list",
	Short: "List recent session files",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _, err := config.Load()
		if err != nil {
			return err
		}
		st := session.NewStore(cfg)
		metas, err := st.List()
		if err != nil {
			return err
		}
		fmt.Printf("%-10s %-24s %-24s %8s\n", "ID", "Started", "Updated", "Bytes")
		for _, m := range metas {
			fmt.Printf("%-10s %-24s %-24s %8d\n",
				m.ID,
				m.StartedAt.UTC().Format("2006-01-02 15:04"),
				m.UpdatedAt.UTC().Format("2006-01-02 15:04"),
				m.Size,
			)
		}
		return nil
	},
}

var sessionShowCmd = &cobra.Command{
	Use:   "show [id]",
	Short: "Print session JSON to stdout",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _, err := config.Load()
		if err != nil {
			return err
		}
		st := session.NewStore(cfg)
		path, err := st.FindByID(args[0])
		if err != nil {
			return err
		}
		sess, err := session.LoadFile(path)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(sess, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	},
}

var sessionExportCmd = &cobra.Command{
	Use:   "export [id]",
	Short: "Export session as Markdown",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _, err := config.Load()
		if err != nil {
			return err
		}
		st := session.NewStore(cfg)
		path, err := st.FindByID(args[0])
		if err != nil {
			return err
		}
		sess, err := session.LoadFile(path)
		if err != nil {
			return err
		}
		fmt.Print(session.ExportMarkdown(sess))
		return nil
	},
}

var sessionDeleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a session file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _, err := config.Load()
		if err != nil {
			return err
		}
		st := session.NewStore(cfg)
		path, err := st.FindByID(args[0])
		if err != nil {
			return err
		}
		return os.Remove(path)
	},
}

func init() {
	sessionCmd.AddCommand(sessionListCmd)
	sessionCmd.AddCommand(sessionShowCmd)
	sessionCmd.AddCommand(sessionExportCmd)
	sessionCmd.AddCommand(sessionDeleteCmd)
}
