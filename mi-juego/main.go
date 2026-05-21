package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

var opciones = []string{"piedra", "papel", "tijera"}

func elegirComputador() string {
	rand.Seed(time.Now().UnixNano())
	return opciones[rand.Intn(3)]
}

func decidirGanador(jugador, computador string) string {
	if jugador == computador {
		return "¡Empate! 🤝"
	}

	gana := map[string]string{
		"piedra": "tijera",
		"tijera": "papel",
		"papel":  "piedra",
	}

	if gana[jugador] == computador {
		return "¡Ganaste! 🏆"
	}
	return "Perdiste... 💀"
}

func manejarInicio(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/index.html")
}

func manejarJugar(w http.ResponseWriter, r *http.Request) {
	jugador := r.FormValue("jugador")

	if jugador != "piedra" && jugador != "papel" && jugador != "tijera" {
		fmt.Fprintf(w, "Opción inválida")
		return
	}

	computador := elegirComputador()
	resultado  := decidirGanador(jugador, computador)

	emojis := map[string]string{
		"piedra": "🪨",
		"papel":  "📄",
		"tijera": "✂️",
	}

	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="es">
<head>
    <meta charset="UTF-8">
    <title>Resultado</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body {
            font-family: sans-serif;
            background: #1a1a2e;
            color: #eee;
            display: flex;
            flex-direction: column;
            align-items: center;
            justify-content: center;
            min-height: 100vh;
        }
        .tarjeta {
            background: #16213e;
            padding: 2rem 3rem;
            border-radius: 20px;
            border: 2px solid #444;
            text-align: center;
        }
        .versus {
            display: flex;
            align-items: center;
            justify-content: center;
            gap: 2rem;
            font-size: 4rem;
            margin-bottom: 1rem;
        }
        .vs { font-size: 1.5rem; color: #888; }
        .resultado {
            font-size: 1.5rem;
            color: #bc4568;
            font-weight: bold;
            margin-bottom: 1.5rem;
        }
        .boton {
            padding: 0.6rem 1.5rem;
            font-size: 1rem;
            background: #bc4568;
            color: white;
            border: none;
            border-radius: 10px;
            cursor: pointer;
            text-decoration: none;
            display: inline-block;
        }
        .boton:hover { background: #c75970; }
    </style>
</head>
<body>
    <div class="tarjeta">
        <div class="versus">
            <div>%s<div style="font-size:1rem;color:#aaa">Tú</div></div>
            <div style="font-size:1.5rem">VS</div>
            <div>%s<div style="font-size:1rem;color:#aaa">Computador</div></div>
        </div>
        <div class="resultado">%s</div>
        <a class="boton" href="/">Jugar de nuevo</a>
    </div>
</body>
</html>`, emojis[jugador], emojis[computador], resultado)
}

func main() {
	http.HandleFunc("/", manejarInicio)
	http.HandleFunc("/jugar", manejarJugar)

	fmt.Println("Servidor corriendo en http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}