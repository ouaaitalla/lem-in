package utils



type Room struct {
    Name string
    X    int
    Y    int
    IsStart bool
    IsEnd bool
}

type Farm struct {
    Ants int
    Rooms map[string]*Room
    Links [][2]string
    Start string
    End string
}

type Edge struct {
    To   int
    Rev  int
    Cap  int
    Orig int
}

type Graph struct {
    Adj [][]*Edge
}

type Path struct {
    Rooms []string
}
