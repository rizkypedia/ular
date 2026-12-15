package models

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
