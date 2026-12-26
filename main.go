package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"rogue-like/internal/tui"
)

type configCLI struct {
	fps  int
	seed uint64
}

func main() {
	codigo := executar(os.Args[1:], os.Stderr, func(modelo tea.Model) error {
		programa := tea.NewProgram(modelo, tea.WithAltScreen())
		_, err := programa.Run()
		return err
	})
	if codigo != 0 {
		os.Exit(codigo)
	}
}

func analisarFlags(args []string, seedPadrao uint64, stderr io.Writer) (configCLI, error) {
	fs := flag.NewFlagSet("terminal-roguelike-elements", flag.ContinueOnError)
	fs.SetOutput(stderr)

	fps := fs.Int("fps", tui.FPSPadrao, "taxa de quadros alvo (15 a 60)")
	seedStr := fs.String("seed", "", "semente numerica deterministica (inteiro nao-negativo)")

	if err := fs.Parse(args); err != nil {
		return configCLI{}, err
	}

	if *fps < tui.FPSMinimo || *fps > tui.FPSMaximo {
		return configCLI{}, fmt.Errorf("valor invalido para --fps=%d: informe um inteiro entre %d e %d",
			*fps, tui.FPSMinimo, tui.FPSMaximo)
	}

	seed := seedPadrao
	if strings.TrimSpace(*seedStr) != "" {
		valor, err := strconv.ParseUint(strings.TrimSpace(*seedStr), 10, 64)
		if err != nil {
			return configCLI{}, fmt.Errorf("valor invalido para --seed=%q: informe um inteiro nao-negativo", *seedStr)
		}
		seed = valor
	}

	return configCLI{
		fps:  *fps,
		seed: seed,
	}, nil
}

func executar(args []string, stderr io.Writer, iniciarPrograma func(tea.Model) error) int {
	cfg, err := analisarFlags(args, uint64(time.Now().UnixNano()), stderr)
	if err != nil {
		fmt.Fprintf(stderr, "erro de configuracao: %v\n", err)
		return 2
	}

	infoTerm := tui.DetectarTerminal()
	app := tui.NovaApp(tui.ConfigApp{
		FPS:       cfg.fps,
		Seed:      cfg.seed,
		TrueColor: infoTerm.TrueColor,
	})

	if err := iniciarPrograma(app); err != nil {
		fmt.Fprintf(stderr, "erro ao executar aplicacao: %v\n", err)
		return 1
	}

	return 0
}
