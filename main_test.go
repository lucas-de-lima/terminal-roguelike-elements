package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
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

func TestFronteiraOfflineZeroRedeEDisco(t *testing.T) {
	importsProibidos := []string{
		"net",
		"net/http",
		"net/rpc",
		"os/exec",
		"github.com/charmbracelet/wish",
	}
	escritasDiscoProibidas := map[string]bool{
		"WriteFile": true,
		"Create":    true,
		"OpenFile":  true,
		"Mkdir":     true,
		"MkdirAll":  true,
	}

	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			nome := d.Name()
			if nome == ".git" || nome == "dist" || nome == ".harness" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		arquivo, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			t.Fatalf("falha ao analisar %s: %v", path, parseErr)
		}

		ehPacoteJogo := strings.Contains(filepath.ToSlash(path), "internal/jogo/")

		for _, imp := range arquivo.Imports {
			impPath, unqErr := strconv.Unquote(imp.Path.Value)
			if unqErr != nil {
				continue
			}
			for _, proibido := range importsProibidos {
				if impPath == proibido || strings.HasPrefix(impPath, proibido+"/") {
					t.Fatalf("AC-SEC-05 violado em %s: import proibido %q", path, impPath)
				}
			}
			if ehPacoteJogo {
				if strings.Contains(impPath, "bubbletea") || strings.Contains(impPath, "lipgloss") || strings.Contains(impPath, "termenv") {
					t.Fatalf("internal/jogo deve ser 100%% headless; import proibido em %s: %q", path, impPath)
				}
			}
		}

		ast.Inspect(arquivo, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			if ident.Name == "os" && escritasDiscoProibidas[sel.Sel.Name] {
				t.Fatalf("AC-SEC-05 violado em %s: escrita persistente em disco os.%s proibida na V1", path, sel.Sel.Name)
			}
			return true
		})

		return nil
	})
	if err != nil {
		t.Fatalf("erro ao percorrer repositorio: %v", err)
	}
}
