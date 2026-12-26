package main

import (
	"bytes"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestAnalisarFlagsBordasFPSESeed(t *testing.T) {
	casosInvalidos := []struct {
		nome string
		args []string
	}{
		{nome: "fps zero", args: []string{"--fps=0"}},
		{nome: "fps negativo", args: []string{"--fps=-5"}},
		{nome: "fps abaixo do minimo", args: []string{"--fps=14"}},
		{nome: "fps acima do maximo", args: []string{"--fps=9999"}},
		{nome: "fps texto", args: []string{"--fps=abc"}},
		{nome: "seed invalida", args: []string{"--seed=invalido"}},
		{nome: "seed negativa", args: []string{"--seed=-1"}},
	}

	for _, tc := range casosInvalidos {
		t.Run(tc.nome, func(t *testing.T) {
			var stderr bytes.Buffer
			codigo := executar(tc.args, &stderr, func(tea.Model) error {
				t.Fatalf("nao deveria iniciar o programa TUI quando flags sao invalidas")
				return nil
			})
			if codigo == 0 {
				t.Fatalf("esperado exit code != 0 para %v", tc.args)
			}
			if strings.TrimSpace(stderr.String()) == "" {
				t.Fatalf("esperada mensagem de erro em stderr para %v", tc.args)
			}
		})
	}
}

func TestAnalisarFlagsValoresValidosEPadrao(t *testing.T) {
	var stderr bytes.Buffer
	cfgPadrao, err := analisarFlags(nil, 12345, &stderr)
	if err != nil {
		t.Fatalf("flags vazias nao deveriam falhar: %v", err)
	}
	if cfgPadrao.fps != 30 {
		t.Fatalf("fps padrao esperado 30, obtido %d", cfgPadrao.fps)
	}
	if cfgPadrao.seed != 12345 {
		t.Fatalf("seed padrao esperada 12345, obtida %d", cfgPadrao.seed)
	}

	cfgCustom, err := analisarFlags([]string{"--fps=60", "--seed=987654321"}, 1, &stderr)
	if err != nil {
		t.Fatalf("flags validas nao deveriam falhar: %v", err)
	}
	if cfgCustom.fps != 60 || cfgCustom.seed != 987654321 {
		t.Fatalf("esperado fps=60 seed=987654321, obtido %+v", cfgCustom)
	}
}
