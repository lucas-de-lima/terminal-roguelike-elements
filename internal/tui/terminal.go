package tui

import (
	"os"
	"strings"

	"github.com/muesli/termenv"
)

const (
	LarguraMinima = 80
	AlturaMinima  = 24
	LarguraMaxima = 300
	AlturaMaxima  = 120
)

// InfoTerminal resume as capacidades visuais detectadas do emulador de terminal.
type InfoTerminal struct {
	TrueColor bool
	Perfil    termenv.Profile
}

// DetectarTerminal consulta o perfil termenv e variaveis de ambiente padrao.
func DetectarTerminal() InfoTerminal {
	perfil := termenv.ColorProfile()
	return InfoTerminal{
		TrueColor: DetectarTrueColor(perfil, os.Getenv),
		Perfil:    perfil,
	}
}

// DetectarTrueColor determina suporte 24-bit a partir do perfil termenv e env vars.
func DetectarTrueColor(perfil termenv.Profile, env func(string) string) bool {
	if perfil == termenv.TrueColor {
		return true
	}
	if env == nil {
		return false
	}
	colorTerm := strings.ToLower(env("COLORTERM"))
	if strings.Contains(colorTerm, "truecolor") || strings.Contains(colorTerm, "24bit") {
		return true
	}
	if env("WT_SESSION") != "" {
		return true
	}
	term := strings.ToLower(env("TERM"))
	if strings.Contains(term, "direct") {
		return true
	}
	return false
}

// NormalizarViewport valida minimo 80x24 e aplica clamp maximo 300x120 (AC-SEC-02).
func NormalizarViewport(largura, altura int) (w, h int, pequeno bool) {
	if largura < 0 {
		largura = 0
	}
	if altura < 0 {
		altura = 0
	}
	if largura < LarguraMinima || altura < AlturaMinima {
		return largura, altura, true
	}
	if largura > LarguraMaxima {
		largura = LarguraMaxima
	}
	if altura > AlturaMaxima {
		altura = AlturaMaxima
	}
	return largura, altura, false
}
