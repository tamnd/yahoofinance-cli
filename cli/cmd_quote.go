package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) quoteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "quote <symbol> [symbol2 ...]",
		Short: "Show current quote for one or more ticker symbols",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var quotes []any
			for _, sym := range args {
				a.progressf("fetching quote for %s...", sym)
				q, err := a.client.Quote(cmd.Context(), sym)
				if err != nil {
					_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "yf: %s: %v\n", sym, err)
					continue
				}
				quotes = append(quotes, q)
			}
			if len(quotes) == 0 {
				return codeError(exitNoData, nil)
			}
			r := NewRenderer(cmd.OutOrStdout(), Format(a.output), a.fields, a.noHeader, a.template)
			for _, q := range quotes {
				if err := r.Render(q); err != nil {
					return codeError(exitError, err)
				}
			}
			return nil
		},
	}
	return cmd
}
