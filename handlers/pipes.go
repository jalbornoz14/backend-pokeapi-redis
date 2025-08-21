package handlers

type Pokemon struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokemonListResponse struct {
	Count   int       `json:"count"`
	Results []Pokemon `json:"results"`
}