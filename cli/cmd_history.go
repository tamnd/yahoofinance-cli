package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tamnd/yahoofinance-cli/yahoofinance"
)

var validRanges = map[string]bool{
	"1d": true, "5d": true, "1mo": true, "3mo": true,
	"6mo": true, "1y": true, "2y": true, "5y": true,
}

var validIntervals = map[string]bool{
	"1m": true, "5m": true, "15m": true,
	"1d": true, "1wk": true, "1mo": true,
}

func (a *App) historyCmd() *cobra.Command {
	var (
		histRange    string
		histInterval string
	)
	cmd := &cobra.Command{
		Use:   "history <symbol>",
		Short: "Show price history for a ticker symbol",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !validRanges[histRange] {
				return codeError(exitUsage, fmt.Errorf("invalid range %q; valid: 1d 5d 1mo 3mo 6mo 1y 2y 5y", histRange))
			}
			if !validIntervals[histInterval] {
				return codeError(exitUsage, fmt.Errorf("invalid interval %q; valid: 1m 5m 15m 1d 1wk 1mo", histInterval))
			}
			sym := args[0]
			a.progressf("fetching history for %s (%s / %s)...", sym, histRange, histInterval)
			pts, err := a.client.History(cmd.Context(), sym, yahoofinance.HistoryOptions{
				Range:    histRange,
				Interval: histInterval,
			})
			if err != nil {
				return codeError(exitError, err)
			}
			return a.renderOrEmpty(pts, len(pts))
		},
	}
	cmd.Flags().StringVar(&histRange, "range", "1mo", "time range: 1d 5d 1mo 3mo 6mo 1y 2y 5y")
	cmd.Flags().StringVar(&histInterval, "interval", "1d", "candle interval: 1m 5m 15m 1d 1wk 1mo")
	return cmd
}
