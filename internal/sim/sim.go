package sim

import (
	"fmt"
	paths "lem-in/path"
	"sort"
)

type Move struct {
	Ant  int // 1-based id
	Room int // room index
}

type Plan struct {
	Turns [][]Move // Turns[t] is the moves in turn t (0-based)
}

func Schedule(sel []paths.Path, ants int) Plan {
	sort.SliceStable(sel, func(i, j int) bool { return len(sel[i]) < len(sel[j]) })
	k := len(sel)
	if k == 0 || ants <= 0 {
		return Plan{}
	}
	type slot struct{ idx, load int }
	loads := make([]int, k)
	for a := 0; a < ants; a++ {
		best := 0
		bestFinish := loads[0] + len(sel[0]) - 1
		for i := 1; i < k; i++ {
			fin := loads[i] + len(sel[i]) - 1
			if fin < bestFinish {
				best = i
				bestFinish = fin
			}
		}
		loads[best]++
	}
	var turns [][]Move
	antsAssigned := make([]int, k)
	antsFinished := 0
	totalAnts := ants
	type inFlight struct {
		p   int
		pos int
		id  int
	}
	var active []inFlight
	antCounter := 0

	for antsFinished < totalAnts {
		var thisTurn []Move
		var nextActive []inFlight
		for _, a := range active {
			if a.pos+1 < len(sel[a.p]) {
				a.pos++
				thisTurn = append(thisTurn, Move{Ant: a.id, Room: sel[a.p][a.pos]})
				if a.pos+1 < len(sel[a.p]) {
					nextActive = append(nextActive, a)
				} else {
					antsFinished++
				}
			}
		}
		for i := 0; i < k; i++ {
			if antsAssigned[i] < loads[i] {
				antCounter++
				antsAssigned[i]++
				if len(sel[i]) == 1 { // start==end
					antsFinished++
					continue
				}
				mv := Move{Ant: antCounter, Room: sel[i][1]}
				thisTurn = append(thisTurn, mv)
				if len(sel[i]) > 2 { // still in-flight
					nextActive = append(nextActive, inFlight{p: i, pos: 1, id: antCounter})
				} else {
					antsFinished++
				}
			}
		}
		sort.SliceStable(thisTurn, func(i, j int) bool {
			// if thisTurn[i].Room != thisTurn[j].Room {
			// 	return thisTurn[i].Room < thisTurn[j].Room
			// }
			return thisTurn[i].Ant < thisTurn[j].Ant
		})
		if len(thisTurn) > 0 {
			turns = append(turns, thisTurn)
		}
		active = nextActive
	}
	return Plan{Turns: turns}
}

func FormatMoves(moves []Move, roomName func(int) string) string {

	if len(moves) == 0 {
		return ""
	}
	out := make([]byte, 0, len(moves)*8)
	for i, mv := range moves {
		if i > 0 {
			out = append(out, ' ')
		}
		s := fmt.Sprintf("L%d-%s", mv.Ant, roomName(mv.Room))
		out = append(out, s...)
	}
	return string(out)
}
