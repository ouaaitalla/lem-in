package utils

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Room struct {
	Name  string
	X     int
	Y     int
	Links []*Room
}

type Farm struct {
	Ants  int
	Rooms map[string]*Room
	Start *Room
	End   *Room
}

func ExitError(msg string) {
	fmt.Println("ERROR: invalid data format,", msg)
	os.Exit(1)
}

func ParseFile(filename string) (*Farm, error) {
	// Open the file passed as argument.
	// If the file cannot be opened (wrong name, no permission, etc.),
	// return an error instead of letting the program crash.
	file, err := os.Open(filename)
	if err != nil {
		return nil, errors.New("cannot open file")
	}

	// Ensure the file is properly closed when the function finishes,
	// even if an error happens later.
	defer file.Close()

	// Create a buffered scanner to read the file line by line.
	// The scanner will allow us to iterate through the file
	// using scanner.Scan() and get each line with scanner.Text().
	scanner := bufio.NewScanner(file)

	// Initialize a new Farm with an empty Rooms map (ready to store rooms).
	farm := &Farm{
		Rooms: make(map[string]*Room),
	}

	lineNumber := 0
	expectStart := false
	expectEnd := false
	parsingLinks := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		lineNumber++
		// Skip empty lines
		if line == "" {
			continue
		}

		// Skip comments except commands
		if strings.HasPrefix(line, "#") && line != "##start" && line != "##end" {
			continue
		}

		// First line = ants
		if lineNumber == 1 {
			ants, err := strconv.Atoi(line)
			if err != nil || ants <= 0 {
				return nil, errors.New("invalid number of ants")
			}
			farm.Ants = ants
			continue
		}

		// Commands
		if line == "##start" {
			if farm.Start != nil {
				return nil, errors.New("multiple start rooms")
			}
			expectStart = true
			continue
		}
		// Commands
		if line == "##end" {
			if farm.End != nil {
				return nil, errors.New("multiple end rooms")
			}
			expectEnd = true
			continue
		}

		// Link line
		if strings.Contains(line, "-") {
			parsingLinks = true
			err := parseLink(line, farm)
			if err != nil {
				return nil, err
			}
			continue
		}

		// Room line , ila badina f links makhassch nzido rooms moraha
		if parsingLinks {
			return nil, errors.New("room defined after links")
		}
		// struct room
		room, err := parseRoom(line)
		if err != nil {
			return nil, err
		}
		// if name is deja exist return error
		if _, exists := farm.Rooms[room.Name]; exists {
			return nil, errors.New("duplicate room")
		}
		// add room in map
		farm.Rooms[room.Name] = room
		// if expectStart= true then this room is start room
		if expectStart {
			farm.Start = room
			expectStart = false
		}
		// if expectend = true then this room is end room
		if expectEnd {
			farm.End = room
			expectEnd = false
		}
	}

	if farm.Start == nil || farm.End == nil {
		return nil, errors.New("missing start or end room")
	}

	return farm, nil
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
	// Split line 3la "-" bach njibo juj names
	parts := strings.Split(line, "-")
	// ila ma kan kayen kter mn joj ya3ni machi link
	if len(parts) != 2 {
		return errors.New("invalid link format")
	}
	// check wach room kayna wla la ila kanet chi room makaynach ya3ni error
	r1, ok1 := farm.Rooms[parts[0]]
	r2, ok2 := farm.Rooms[parts[1]]

	if !ok1 || !ok2 {
		return errors.New("link to unknown room")
	}

	if r1 == r2 {
		return errors.New("room linked to itself")
	}
	// Validation: check for duplicate links
	for _, linked := range r1.Links {
		if linked == r2 {
			return errors.New("duplicate link")
		}
	}
	// Add bidirectional link
	// Room1 knows Room2 and Room2 knows Room1
	r1.Links = append(r1.Links, r2)
	r2.Links = append(r2.Links, r1)

	return nil
}
