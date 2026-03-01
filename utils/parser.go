package utils

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
)

func ParseFarmFile(path string) ([]string, *Farm, error) {

	// Open the file passed as argument.
	// If the file cannot be opened (wrong name, no permission, etc.),
	// return an error instead of letting the program crash.
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, errors.New("cannot open file")
	}

	// Ensure the file is properly closed when the function finishes,
	// even if an error happens later.
	defer file.Close()

	// Create a buffered scanner to read the file line by line.
	// The scanner will allow us to iterate through the file
	// using scanner.Scan() and get each line with scanner.Text().
	scanner := bufio.NewScanner(file)
	raw := []string{}
	farm := &Farm{
		Rooms: make(map[string]*Room),
		Links: make([][2]string, 0),
	}

	var antsRead bool
	var parsingLinks bool
	var pendingCmd string // "start" or "end"

	for scanner.Scan() {
		rawLine := scanner.Text()
		raw = append(raw, rawLine)

		line := strings.TrimSpace(rawLine)
		// Keep blank lines and comments in raw output but ignore them for parsing.
		if line == "" {
			continue
		}

		// Handle commands and comments.
		if strings.HasPrefix(line, "#") {
			if line == "##start" || line == "##end" {
				// a command must be directly followed (eventually) by a room.
				if pendingCmd != "" {
					return raw, nil, errors.New("command not followed by room")
				}
				if parsingLinks {
					return raw, nil, errors.New("command after links")
				}
				if line == "##start" {
					if farm.Start != "" {
						return raw, nil, errors.New("multiple start rooms")
					}
					pendingCmd = "start"
				} else {
					if farm.End != "" {
						return raw, nil, errors.New("multiple end rooms")
					}
					pendingCmd = "end"
				}
				continue
			}
			// ordinary comment: skip parsing but keep raw
			continue
		}

		// First non-comment, non-empty, non-command line must be ants.
		if !antsRead {
			ants, err := strconv.Atoi(line)
			if err != nil || ants <= 0 {
				return raw, nil, errors.New("invalid number of ants")
			}
			farm.Ants = ants
			antsRead = true
			continue
		}

		// Detect a link line:
		// Must contain exactly one '-' and consist of a single token (no spaces).
		isLink := strings.Count(line, "-") == 1 && len(strings.Fields(line)) == 1 && strings.Contains(line, "-")
		if isLink {
			parsingLinks = true
			// Don't allow links before ants (already guaranteed by antsRead check).
			parts := strings.SplitN(line, "-", 2)
			a := parts[0]
			b := parts[1]
			if a == "" || b == "" {
				return raw, nil, errors.New("invalid link format")
			}
			// Both rooms must already exist
			_, ok1 := farm.Rooms[a]
			_, ok2 := farm.Rooms[b]
			if !ok1 || !ok2 {
				return raw, nil, errors.New("link to unknown room")
			}
			if a == b {
				return raw, nil, errors.New("room linked to itself")
			}
			// Prevent duplicate undirected links
			for _, ln := range farm.Links {
				if (ln[0] == a && ln[1] == b) || (ln[0] == b && ln[1] == a) {
					return raw, nil, errors.New("duplicate link")
				}
			}
			farm.Links = append(farm.Links, [2]string{a, b})
			continue
		}

		// If we've already started parsing links, rooms are not allowed afterwards.
		if parsingLinks {
			return raw, nil, errors.New("room defined after links")
		}

		// Parse room line: expect exactly 3 fields: name x y
		parts := strings.Fields(line)
		if len(parts) != 3 {
			return raw, nil, errors.New("invalid room format")
		}
		name := parts[0]
		if strings.HasPrefix(name, "L") || strings.HasPrefix(name, "#") || strings.Contains(name, "-") {
			return raw, nil, errors.New("invalid room name")
		}
		x, errx := strconv.Atoi(parts[1])
		y, erry := strconv.Atoi(parts[2])
		if errx != nil || erry != nil {
			return raw, nil, errors.New("invalid room coordinates")
		}
		// Duplicate name
		if _, exists := farm.Rooms[name]; exists {
			return raw, nil, errors.New("duplicate room")
		}
		// Duplicate coordinates
		for _, er := range farm.Rooms {
			if er.X == x && er.Y == y {
				return raw, nil, errors.New("duplicate room coordinates")
			}
		}
		room := &Room{
			Name: name,
			X:    x,
			Y:    y,
		}
		// Attach pending command if any
		if pendingCmd == "start" {
			farm.Start = name
			room.IsStart = true
			pendingCmd = ""
		} else if pendingCmd == "end" {
			farm.End = name
			room.IsEnd = true
			pendingCmd = ""
		}
		farm.Rooms[name] = room
	}

	// scanner error check
	if err := scanner.Err(); err != nil {
		return raw, nil, errors.New("cannot read file")
	}

	// Final validations
	if !antsRead {
		return raw, nil, errors.New("invalid number of ants")
	}
	if pendingCmd != "" {
		return raw, nil, errors.New("command not followed by room")
	}
	if farm.Start == "" || farm.End == "" {
		return raw, nil, errors.New("missing start or end room")
	}

	return raw, farm, nil
}

func pathExists(farm *Farm) bool {
	adj := make(map[string][]string)
	for _, ln := range farm.Links {
		a := ln[0]
		b := ln[1]
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
	}

	start := farm.Start
	end := farm.End
	if start == "" || end == "" {
		return false
	}
	visited := make(map[string]bool)
	queue := []string{start}
	visited[start] = true

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == end {
			return true
		}
		for _, nb := range adj[cur] {
			if !visited[nb] {
				visited[nb] = true
				queue = append(queue, nb)
			}
		}
	}
	return false
}

// parseRoom katakhod line (string) li fih ma3loumat dyal room
// format expected: "name x y"
// katrja3 pointer l Room ila kolchi s7i7, w error ila kayn chi mochkil
func parseRoom(line string) (*Room, error) {
	// Kat9sem line 3la hsab space
	parts := strings.Fields(line)
	// Khassna exactly 3 parts: name, x, y
	if len(parts) != 3 {
		return nil, errors.New("invalid room format")
	}

	name := parts[0]
	// Smiyat room ma khas-ha tbda b "L" wla "#"
	// 7it had symbols 3andhom ma3na f projet (commands/comments)
	if strings.HasPrefix(name, "L") || strings.HasPrefix(name, "#") {
		return nil, errors.New("invalid room name")
	}
	// Kan7awlo x w y mn string l integer
	x, err1 := strconv.Atoi(parts[1])
	y, err2 := strconv.Atoi(parts[2])
	// Ila ma t7awloch l numbers kayen error
	if err1 != nil || err2 != nil {
		return nil, errors.New("invalid room coordinates")
	}
	// Ila kolchi s7i7, kanrja3o pointer l Room jdida
	return &Room{
		Name: name,
		X:    x,
		Y:    y,
	}, nil
}

// parseLink katakhod line li fih link dyal juj rooms f format "room1-room2"
// katverify format, ka tchecki ila rooms f farm, w katdir connection bidirectional
func parseLink(line string, farm *Farm) error {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return errors.New("invalid link format")
	}
	a := parts[0]
	b := parts[1]
	if a == "" || b == "" {
		return errors.New("invalid link format")
	}
	if a == b {
		return errors.New("room linked to itself")
	}
	if _, ok := farm.Rooms[a]; !ok {
		return errors.New("link to unknown room")
	}
	if _, ok := farm.Rooms[b]; !ok {
		return errors.New("link to unknown room")
	}
	for _, ln := range farm.Links {
		if (ln[0] == a && ln[1] == b) || (ln[0] == b && ln[1] == a) {
			return errors.New("duplicate link")
		}
	}
	farm.Links = append(farm.Links, [2]string{a, b})
	return nil
}
