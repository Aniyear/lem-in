package graph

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
	return nil, nil
}
