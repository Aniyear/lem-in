package graph

import (
	"errors"
	"fmt"
)

type Graph struct {
	Rooms    []Room
	Relation [][]int // list of room indices - room to room connection
	Start    int
	End      int
}

type Room struct {
	Name string
	X    int
	Y    int
}

func NewGraph(rooms []Room, links [][2]int, start, end int) (*Graph, error) {
	if start < 0 || start >= len(rooms) || end < 0 || end >= len(rooms) {
		return nil, errors.New("invalid start or end index")
	}
	if start == end {
		return nil, errors.New("start and end must be different rooms")
	}

	relation := make([][]int, len(rooms))
	for _, link := range links {
		first, second := link[0], link[1]
		if first == second || first < 0 || second < 0 || first >= len(rooms) || second >= len(rooms) {
			return nil, fmt.Errorf("invalid link %v", link)
		}
		relation[first] = append(relation[first], second)
		relation[second] = append(relation[second], first)
	}

	for i := range relation {
		relation[i] = uniquePreserveOrder(relation[i])
	}

	graph := &Graph{Rooms: append([]Room(nil), rooms...), Relation: relation, Start: start, End: end}
	return graph, nil
}


func uniquePreserveOrder(a []int) []int {
	if len(a) == 0 {
		return a
	}
	seen := make(map[int]bool, len(a))
	out := make([]int, 0, len(a))
	for _, v := range a {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
