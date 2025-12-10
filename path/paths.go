package paths

import (
	"container/list"
	"lem-in/internal/graph"
	"math"
	"sort"
)

type Path []int

func FindShortestPath(g *graph.Graph) []Path {
	var used = make([]bool, len(g.Rooms))
	used[g.Start] = false
	used[g.End] = false

	var all []Path

	for {
		p := bfsShortest(g, used)
		if p == nil {
			break
		}
		all = append(all, p)
		// mark nodes excluding start/end
		for _, v := range p[1 : len(p)-1] {
			used[v] = true
		}
	}

	sort.SliceStable(all, func(i, j int) bool {
		if len(all[i]) != len(all[j]) {
			return len(all[i]) < len(all[j])
		}
		// lexicographic compare
		a, b := all[i], all[j]
		for k := 0; k < len(a) && k < len(b); k++ {
			if a[k] != b[k] {
				return a[k] < b[k]
			}
		}
		return len(a) < len(b)
	})
	return all
}

func bfsShortest(graph *graph.Graph, used []bool) Path {
	n := len(graph.Rooms)
	prev := make([]int, n)
	for i := range prev {
		prev[i] = -1
	}

	que := list.New()
	que.PushBack(graph.Start)
	prev[graph.Start] = graph.Start
	for que.Len() > 0 {
		elem := que.Front()
		que.Remove(elem)
		roomNum := elem.Value.(int)
		if roomNum == graph.End {
			break
		}
		for _, roomVal := range graph.Relation[roomNum] {
			if prev[roomVal] != -1 {
				continue
			}
			// capacity: cannot enter banned nodes except end, also allow start transitions
			if roomVal != graph.Start && roomVal != graph.End && used[roomVal] {
				continue
			}
			prev[roomVal] = roomNum
			que.PushBack(roomVal)
		}
	}

	if prev[graph.End] == -1 {
		return nil
	}

	// reconstruct
	var path []int
	for val := graph.End; ; val = prev[val] {
		path = append(path, val)
		if val == graph.Start {
			break
		}
	}
	// reverse
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return Path(path)
}

func BestK(all []Path, ants int) (sel []Path, turns int) {
	if len(all) == 0 {
		return nil, math.MaxInt
	}
	bestTurns := math.MaxInt
	bestK := 1
	prefixEdgesSum := 0
	for k := 1; k <= len(all); k++ {
		// use path length in edges = len(path)-1
		prefixEdgesSum += len(all[k-1]) - 1
		turns := int(math.Ceil(float64(ants+prefixEdgesSum-k) / float64(k)))
		if turns < bestTurns {
			bestTurns = turns
			bestK = k
		}
	}
	return append([]Path(nil), all[:bestK]...), bestTurns
}
