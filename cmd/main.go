package main

import (
	"flag"
	"fmt"
	"lem-in/internal/parse"
	"lem-in/internal/pretty"
	"lem-in/internal/sim"
	paths "lem-in/path"
	"os"
)

func main() {

	quiet := flag.Bool("quiet", false, "quiet mode: dont show input values")
	verify := flag.Bool("verify", false, "verify mode: verify results after simulation")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] <input-file>\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Flags:")
		flag.PrintDefaults()
	}

	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	inputPath := flag.Arg(0)
	file, err := os.Open(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: cannot open input file %s: %v\n", inputPath, err)
		os.Exit(1)
	}

	defer file.Close()

	given, err := parse.Parse(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: cannot parse input file %s: %v\n", inputPath, err)
		os.Exit(1)
	}

	all := paths.FindShortestPath(given.Graph)

	if len(all) == 0 {
		fmt.Fprintln(os.Stderr, "ERROR: no path from start to end")
		os.Exit(1)
	}
	sel, _ := paths.BestK(all, given.Ants)
	plan := sim.Schedule(sel, given.Ants)
	if *verify {
		if err := verifyPlan(given, plan, sel); err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
			os.Exit(1)
		}
	}
	roomName := func(i int) string { return given.RoomName[i] }
	if err := pretty.Print(os.Stdout, given.Echo, plan, roomName, *quiet); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}

}

func verifyPlan(p *parse.Parsed, plan sim.Plan, sel []paths.Path) error {
	end := p.Graph.End
	done := map[int]int{}
	for _, t := range plan.Turns {
		for _, mv := range t {
			if mv.Room == end {
				done[mv.Ant]++
			}
		}
	}
	if len(done) != p.Ants {
		return fmt.Errorf("not all ants reached end: %d/%d", len(done), p.Ants)
	}
	for id, c := range done {
		if c != 1 {
			return fmt.Errorf("ant %d reached end %d times", id, c)
		}
	}
	return nil
}
