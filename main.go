package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
)

type Data struct {
	Grid    [][]string
	Turn    string
	Pseudo  string
	Scores  map[string]int
	Message string
	Players map[string]string
	Winner  string
}

var grid [][]string
var turn = "Rouge"
var scores = map[string]int{"Rouge": 0, "Jaune": 0}
var players = map[string]string{"Rouge": "Joueur Rouge", "Jaune": "Joueur Jaune"}

func seq(n int) []int {
	res := make([]int, n)
	for i := 0; i < n; i++ {
		res[i] = i
	}
	return res
}

func getGrid() [][]string {
	res := make([][]string, len(grid))
	for i := range grid {
		res[i] = make([]string, len(grid[i]))
		for j := range grid[i] {
			if grid[i][j] == "Rouge" {
				res[i][j] = "rouge"
			} else if grid[i][j] == "Jaune" {
				res[i][j] = "jaune"
			} else {
				res[i][j] = ""
			}
		}
	}
	return res
}

func play(col int) bool {
	if col < 0 || col > 6 {
		return false
	}
	for i := 5; i >= 0; i-- {
		if grid[i][col] == "" {
			grid[i][col] = turn
			return true
		}
	}
	return false
}

func nextPlayer() {
	if turn == "Rouge" {
		turn = "Jaune"
	} else {
		turn = "Rouge"
	}
}

func checkWin() bool {
	for i := 0; i < 6; i++ {
		for j := 0; j < 7; j++ {
			if grid[i][j] == "" {
				continue
			}
			if j+3 < 7 && grid[i][j] == grid[i][j+1] && grid[i][j] == grid[i][j+2] && grid[i][j] == grid[i][j+3] {
				return true
			}
			if i+3 < 6 && grid[i][j] == grid[i+1][j] && grid[i][j] == grid[i+2][j] && grid[i][j] == grid[i+3][j] {
				return true
			}
			if i+3 < 6 && j+3 < 7 && grid[i][j] == grid[i+1][j+1] && grid[i][j] == grid[i+2][j+2] && grid[i][j] == grid[i+3][j+3] {
				return true
			}
			if i-3 >= 0 && j+3 < 7 && grid[i][j] == grid[i-1][j+1] && grid[i][j] == grid[i-2][j+2] && grid[i][j] == grid[i-3][j+3] {
				return true
			}
		}
	}
	return false
}

func readScores() {
	_, err := os.Stat("scores.json")
	if os.IsNotExist(err) {
		writeScores()
		return
	}
	d, err := ioutil.ReadFile("scores.json")
	if err != nil {
		fmt.Println("Erreur lecture")
		return
	}
	var s map[string]int
	json.Unmarshal(d, &s)
	for k := range scores {
		if v, ok := s[k]; ok {
			scores[k] = v
		}
	}
}

func writeScores() {
	d, _ := json.MarshalIndent(scores, "", "  ")
	ioutil.WriteFile("scores.json", d, 0644)
}

func render(w http.ResponseWriter, f string, d Data) {
	fm := template.FuncMap{"seq": seq}
	t, _ := template.New(f).Funcs(fm).ParseFiles("templates/" + f)
	t.Execute(w, d)
}

func index(w http.ResponseWriter, r *http.Request) {
	render(w, "accueil.html", Data{Scores: scores, Players: players})
}

func setup(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		pr := r.FormValue("pseudo_rouge")
		pj := r.FormValue("pseudo_jaune")
		if pr != "" {
			players["Rouge"] = pr
		}
		if pj != "" {
			players["Jaune"] = pj
		}

		grid = make([][]string, 6)
		for i := range grid {
			grid[i] = make([]string, 7)
			for j := range grid[i] {
				grid[i][j] = ""
			}
		}
		turn = "Rouge"

		http.Redirect(w, r, "/jeu", 303)
		return
	}
	render(w, "init.html", Data{Scores: scores, Players: players})
}

func game(w http.ResponseWriter, r *http.Request) {
	msg := ""
	win := ""
	if r.Method == "POST" {
		c, _ := strconv.Atoi(r.FormValue("colonne"))
		if play(c) {
			if checkWin() {
				win = turn
				scores[turn]++
				writeScores()
				msg = players[turn] + " a gagné !"
			} else {
				nextPlayer()
			}
		} else {
			msg = "Colonne pleine"
		}
	}
	render(w, "jeu.html", Data{Grid: getGrid(), Turn: turn, Pseudo: players[turn], Scores: scores, Message: msg, Players: players, Winner: win})
}

func restart(w http.ResponseWriter, r *http.Request) {
	grid = make([][]string, 6)
	for i := range grid {
		grid[i] = make([]string, 7)
		for j := range grid[i] {
			grid[i][j] = ""
		}
	}
	turn = "Rouge"
	http.Redirect(w, r, "/jeu", 303)
}

func quit(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/", 303)
}

func main() {
	grid = make([][]string, 6)
	for i := range grid {
		grid[i] = make([]string, 7)
		for j := range grid[i] {
			grid[i][j] = ""
		}
	}
	readScores()
	http.HandleFunc("/", index)
	http.HandleFunc("/init", setup)
	http.HandleFunc("/jeu", game)
	http.HandleFunc("/nouvelle-partie", restart)
	http.HandleFunc("/accueil", quit)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	fmt.Println("Serveur : http://localhost:8000")
	http.ListenAndServe(":8000", nil)
}
