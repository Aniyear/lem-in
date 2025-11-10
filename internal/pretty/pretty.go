package pretty

import (
	"bufio"
	"fmt"
	"io"

	"lem-in/internal/sim"
)

func Print(w io.Writer, echo []string, plan sim.Plan, roomName func(int) string, quiet bool) error {
	bw := bufio.NewWriter(w)
	defer bw.Flush()
	if !quiet {
		for _, ln := range echo {
			if _, err := fmt.Fprintln(bw, ln); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(bw); err != nil { // blank line
			return err
		}
	}
	for _, t := range plan.Turns {
		line := sim.FormatMoves(t, roomName)
		if line == "" {
			continue
		}
		if _, err := fmt.Fprintln(bw, line); err != nil {
			return err
		}
	}
	return nil
}
