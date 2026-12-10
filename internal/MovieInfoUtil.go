package internal

type Movie struct {
	Title    string   `json:"title"`
	Director string   `json:"director"`
	Writer   []string `json:"writer"`
	Year     int      `json:"year"`
	Genres   []string `json:"genres"`
	Length   int      `json:"length"`
	Plot     string   `json:"plot"`
	Cast     []string `json:"cast"`
}

var ErrMovieInfoFileCreation = "Could not create Movie Info File"

func CreateMovieInfo(movieInfoFile string) {
	movie := Movie{
		Title:    "",
		Director: "",
		Writer:   []string{""},
		Year:     2009,
		Genres:   []string{""},
		Length:   180,
		Plot:     "",
		Cast:     []string{""},
	}
	if err := WriteJSONFile(movieInfoFile, movie); err != nil {
		panic(err)
	}
}
