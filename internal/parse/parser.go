package parse

import (
	"bufio"
	"fmt"
	"io"
	"lem-in/internal/graph"
	//"sort" mb we need to sort rooms
	"strconv"
	"strings"
)

type Parsed struct {
	Graph    *graph.Graph
	Ants     int
	Echo     []string // lines to print before movements
	RoomName []string // mapping index->name
}

func Parse(r io.Reader) (*Parsed, error) {

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
	var lines []string
	var antSet bool

	ants := 0

	type room struct {
		name string
		x, y int
	}
	var rooms []room
	var roomIndex = map[string]int{}
	var linksRaw [][2]string
	var links [][2]int
	startName := ""
	endName := ""
	phase := 0 // 0: ants, 1: rooms, 2: links
	pendingCommand := ""

	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		lines = append(lines, line)

		if line == "" {
			return nil, fmt.Errorf("line %d - empty line ", lineNum)
		}
		if strings.HasPrefix(line, "#") {
			if strings.HasPrefix(line, "##") {
				if line == "##start" || line == "##end" {
					pendingCommand = line
				} else {
					pendingCommand = ""
				}
			}
			continue
		}

		if !antSet {

			antValue, err := strconv.Atoi(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %v", lineNum, err)
			}
			if antValue <= 0 {
				return nil, fmt.Errorf("line %d: ants must be positive", lineNum)
			}
			ants = antValue
			antSet = true
			phase = 1
			continue

		}

		if strings.ContainsRune(line, '-') {
			phase = 2
			parts := strings.Split(line, "-")
			if len(parts) != 2 || len(parts[0]) == 0 || len(parts[1]) == 0 {
				return nil, fmt.Errorf("line %d: invalid format of links", lineNum)
			}

			linksRaw = append(linksRaw, [2]string{parts[0], parts[1]})
			pendingCommand = ""
			continue
		}

		if phase == 2 {
			return nil, fmt.Errorf("line %d: follow the format - no room after links", lineNum)
		}

		//room x y
		fields := strings.Fields(line)
		if len(fields) != 3 {
			return nil, fmt.Errorf("line %d: invalid format of rooms", lineNum)
		}

		roomName := fields[0]
		if strings.HasPrefix(roomName, "#") || strings.HasPrefix(roomName, "L") || strings.ContainsRune(roomName, '-') {
			return nil, fmt.Errorf("line %d: invalid format of rooms", lineNum)
		}

		x, errX := strconv.Atoi(fields[1])
		y, errY := strconv.Atoi(fields[2])
		if errX != nil || errY != nil {
			return nil, fmt.Errorf("line %d: invalid format of room coordinates", lineNum)
		}
		if _, exists := roomIndex[roomName]; exists {
			return nil, fmt.Errorf("line %d: duplicate room %q", lineNum, roomName)
		}
		if pendingCommand == "##start" {
			if startName != "" {
				return nil, fmt.Errorf("line %d: multiple start rooms on line %d", lineNum, lineNum)
			}
			startName = roomName
		} else if pendingCommand == "##end" {
			if endName != "" {
				return nil, fmt.Errorf("line %d: multiple end rooms on line %d", lineNum, lineNum)
			}
			endName = roomName
		}

		pendingCommand = ""
		roomIndex[roomName] = len(rooms)
		rooms = append(rooms, room{roomName, x, y})

	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if !antSet {
		return nil, fmt.Errorf("line %d: no ants number", lineNum)
	}
	if len(rooms) == 0 {
		return nil, fmt.Errorf("line %d: no rooms", lineNum)
	}
	if startName == "" || endName == "" {
		return nil, fmt.Errorf("line %d: start|end not provided", lineNum)
	}

	for _, connection := range linksRaw {
		first, uok := roomIndex[connection[0]]
		second, vok := roomIndex[connection[1]]
		if !uok || !vok {
			return nil, fmt.Errorf("invalid link %s-%s", connection[0], connection[1])
		}
		links = append(links, [2]int{first, second})
	}

	roomObjects := make([]graph.Room, len(rooms))
	for i, r := range rooms {
		roomObjects[i] = graph.Room{Name: r.name, X: r.x, Y: r.y}
	}
	startIdx := roomIndex[startName]
	endIdx := roomIndex[endName]
	graphObj, err := graph.NewGraph(roomObjects, links, startIdx, endIdx)
	if err != nil {
		return nil, err
	}

	rNames := make([]string, len(graphObj.Rooms))
	for i, r := range graphObj.Rooms {
		rNames[i] = r.Name
	}
	return &Parsed{Graph: graphObj, Ants: ants, Echo: lines, RoomName: rNames}, nil

}
