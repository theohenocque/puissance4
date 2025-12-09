package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"sync"
)

const (
	Cols = 7
	Rows = 6
)

type Game struct {
	Board         [Rows][Cols]int
	CurrentPlayer int
	Over          bool                                                                          
	Winner        int
	Mu            sync.Mutex
	Message       string
}

func NewGame() *Game {
	return &Game{CurrentPlayer: 1}
}

func (g *Game) DropToken(c int) (int, error) {
	g.Mu.Lock()
	defer g.Mu.Unlock()

	if g.Over {
		return -1, nil
	}
	if c < 0 || c >= Cols {
		return -1, nil
	}

	for r := Rows - 1; r >= 0; r-- {
		if g.Board[r][c] == 0 {
			g.Board[r][c] = g.CurrentPlayer
			placedRow := r
			if g.checkWin(placedRow, c, g.CurrentPlayer) {
				g.Over = true
				g.Winner = g.CurrentPlayer
				g.Message = "Victoire du joueur " + strconv.Itoa(g.CurrentPlayer) + " !"
			} else if g.isFull() {
				g.Over = true
				g.Winner = 0
				g.Message = "Match nul !"
			} else {
				if g.CurrentPlayer == 1 {
					g.CurrentPlayer = 2
				} else {
					g.CurrentPlayer = 1
				}
				g.Message = ""
			}
			return placedRow, nil
		}
	}
	g.Message = "Colonne pleine !"
	return -1, nil
}

func (g *Game) isFull() bool {
	for c := 0; c < Cols; c++ {
		if g.Board[0][c] == 0 {
			return false
		}
	}
	return true
}

func (g *Game) checkWin(r, c, p int) bool {
	dirs := [][2]int{
		{0, 1},  // horizontal
		{1, 0},  // vertical
		{1, 1},  // diag ↘
		{1, -1}, // diag ↙
	}
	for _, d := range dirs {
		count := 1
		for k := 1; k < 4; k++ {
			nr := r + d[0]*k
			nc := c + d[1]*k
			if nr < 0 || nr >= Rows || nc < 0 || nc >= Cols {
				break
			}
			if g.Board[nr][nc] == p {
				count++
			} else {
				break
			}
		}
		for k := 1; k < 4; k++ {
			nr := r - d[0]*k
			nc := c - d[1]*k
			if nr < 0 || nr >= Rows || nc < 0 || nc >= Cols {
				break
			}
			if g.Board[nr][nc] == p {
				count++
			} else {
				break
			}
		}
		if count >= 4 {
			return true
		}
	}
	return false
}

// -------------------------
// 🔹 Fonction utilitaire : seq
// -------------------------
func seq(n int) []int {
	s := make([]int, n)
	for i := 0; i < n; i++ {
		s[i] = i
	}
	return s
}

// -------------------------
// 🔹 Déclaration du template
// -------------------------
var tpl = template.Must(template.New("index.html").Funcs(template.FuncMap{
	"seq": seq,
}).ParseFiles("templates/index.html"))

func main() {
	game := NewGame()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		game.Mu.Lock()
		data := struct {
			Board         [Rows][Cols]int
			CurrentPlayer int
			Over          bool
			Winner        int
			Message       string
			Cols          int
		}{
			Board:         game.Board,
			CurrentPlayer: game.CurrentPlayer,
			Over:          game.Over,
			Winner:        game.Winner,
			Message:       game.Message,
			Cols:          Cols,
		}
		game.Mu.Unlock()

		if err := tpl.Execute(w, data); err != nil {
			http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		}
	})

	http.HandleFunc("/play", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		colStr := r.FormValue("col")
		col, err := strconv.Atoi(colStr)
		if err == nil {
			_, _ = game.DropToken(col)
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.HandleFunc("/reset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			game = NewGame()
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	log.Println("✅ Serveur lancé sur : http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
