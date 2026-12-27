package render

import (
	"strings"

	"github.com/lucasb-eyer/go-colorful"
)

// RGB representa uma cor TrueColor 24-bit.
type RGB struct {
	R uint8
	G uint8
	B uint8
}

// MisturarRGB interpola duas cores no espaco perceptivo HCL via go-colorful.
func MisturarRGB(a, b RGB, t float64) RGB {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	ca := colorful.Color{
		R: float64(a.R) / 255.0,
		G: float64(a.G) / 255.0,
		B: float64(a.B) / 255.0,
	}
	cb := colorful.Color{
		R: float64(b.R) / 255.0,
		G: float64(b.G) / 255.0,
		B: float64(b.B) / 255.0,
	}
	r, g, bl := ca.BlendHcl(cb, t).Clamped().RGB255()
	return RGB{R: r, G: g, B: bl}
}

// Estilo representa flags de estilo SGR aplicaveis a uma celula.
type Estilo uint8

const (
	EstiloNenhum     Estilo = 0
	EstiloNegrito    Estilo = 1 << 0
	EstiloFraco      Estilo = 1 << 1
	EstiloSublinhado Estilo = 1 << 2
)

// Celula representa um unico caractere 1-coluna com cores 24-bit e estilo.
type Celula struct {
	Runa   rune
	FG     RGB
	BG     RGB
	Estilo Estilo
}

// BufferCelulas mantem um grid 2D contiguo de celulas e um strings.Builder reutilizavel.
type BufferCelulas struct {
	largura int
	altura  int
	celulas []Celula
	saida   strings.Builder
}

// NovoBufferCelulas cria um buffer 2D com dimensoes seguras.
func NovoBufferCelulas(largura, altura int) *BufferCelulas {
	b := &BufferCelulas{}
	b.Redimensionar(largura, altura)
	return b
}

// Redimensionar ajusta as dimensoes do buffer reutilizando memoria quando possivel.
func (b *BufferCelulas) Redimensionar(largura, altura int) {
	if largura < 0 {
		largura = 0
	}
	if altura < 0 {
		altura = 0
	}
	if b.largura == largura && b.altura == altura {
		return
	}
	b.largura = largura
	b.altura = altura
	total := largura * altura
	if cap(b.celulas) < total {
		b.celulas = make([]Celula, total)
	} else {
		b.celulas = b.celulas[:total]
	}
}

// Largura retorna a largura atual do buffer em colunas.
func (b *BufferCelulas) Largura() int {
	return b.largura
}

// Altura retorna a altura atual do buffer em linhas.
func (b *BufferCelulas) Altura() int {
	return b.altura
}

// SanitizarRuna bloqueia runas de controle C0 (< 0x20), DEL (0x7F) e C1 (0x80..0x9F),
// impedindo injecao ANSI/OSC no terminal (AC-SEC-01).
func SanitizarRuna(r rune) rune {
	if r < 0x20 || r == 0x7F || (r >= 0x80 && r <= 0x9F) {
		return ' '
	}
	return r
}

// Limpar preenche todo o buffer com espacos e a cor de fundo informada.
func (b *BufferCelulas) Limpar(bg RGB) {
	padrao := Celula{
		Runa:   ' ',
		FG:     RGB{R: 220, G: 224, B: 235},
		BG:     bg,
		Estilo: EstiloNenhum,
	}
	for i := range b.celulas {
		b.celulas[i] = padrao
	}
}

// DefinirCelula grava uma celula sanitizada caso (x, y) esteja dentro dos limites.
func (b *BufferCelulas) DefinirCelula(x, y int, runa rune, fg, bg RGB, estilo Estilo) {
	if x < 0 || y < 0 || x >= b.largura || y >= b.altura {
		return
	}
	b.celulas[y*b.largura+x] = Celula{
		Runa:   SanitizarRuna(runa),
		FG:     fg,
		BG:     bg,
		Estilo: estilo,
	}
}

// CelulaEm retorna uma copia da celula em (x, y), ou zero-value fora dos limites.
func (b *BufferCelulas) CelulaEm(x, y int) Celula {
	if x < 0 || y < 0 || x >= b.largura || y >= b.altura {
		return Celula{}
	}
	return b.celulas[y*b.largura+x]
}

// EscreverTexto grava texto horizontalmente a partir de (x, y), sanitizando cada runa.
func (b *BufferCelulas) EscreverTexto(x, y int, texto string, fg, bg RGB, estilo Estilo) {
	if y < 0 || y >= b.altura {
		return
	}
	col := x
	for _, r := range texto {
		if col >= b.largura {
			break
		}
		if col >= 0 {
			b.celulas[y*b.largura+col] = Celula{
				Runa:   SanitizarRuna(r),
				FG:     fg,
				BG:     bg,
				Estilo: estilo,
			}
		}
		col++
	}
}

// Renderizar serializa o buffer completo com compressao SGR intra-frame e reset \x1b[0m por linha.
func (b *BufferCelulas) Renderizar() string {
	b.saida.Reset()
	if b.largura == 0 || b.altura == 0 {
		return ""
	}

	// Pre-reserva conservadora para reduzir realocacoes.
	b.saida.Grow(b.largura * b.altura * 4)

	for y := 0; y < b.altura; y++ {
		temEstado := false
		var ultimoFG RGB
		var ultimoBG RGB
		var ultimoEstilo Estilo

		linhaBase := y * b.largura
		for x := 0; x < b.largura; x++ {
			cel := b.celulas[linhaBase+x]

			precisaFG := !temEstado || cel.FG != ultimoFG
			precisaBG := !temEstado || cel.BG != ultimoBG

			if !temEstado || cel.Estilo != ultimoEstilo {
				if temEstado && ultimoEstilo != EstiloNenhum {
					// Reset limpo ao remover flags de estilo; reemite FG/BG em seguida.
					b.saida.WriteString("\x1b[0m")
					precisaFG = true
					precisaBG = true
				}
				if cel.Estilo&EstiloNegrito != 0 {
					b.saida.WriteString("\x1b[1m")
				}
				if cel.Estilo&EstiloFraco != 0 {
					b.saida.WriteString("\x1b[2m")
				}
				if cel.Estilo&EstiloSublinhado != 0 {
					b.saida.WriteString("\x1b[4m")
				}
				ultimoEstilo = cel.Estilo
			}

			if precisaFG {
				b.saida.WriteString("\x1b[38;2;")
				escreverUint8(&b.saida, cel.FG.R)
				b.saida.WriteByte(';')
				escreverUint8(&b.saida, cel.FG.G)
				b.saida.WriteByte(';')
				escreverUint8(&b.saida, cel.FG.B)
				b.saida.WriteByte('m')
				ultimoFG = cel.FG
			}

			if precisaBG {
				b.saida.WriteString("\x1b[48;2;")
				escreverUint8(&b.saida, cel.BG.R)
				b.saida.WriteByte(';')
				escreverUint8(&b.saida, cel.BG.G)
				b.saida.WriteByte(';')
				escreverUint8(&b.saida, cel.BG.B)
				b.saida.WriteByte('m')
				ultimoBG = cel.BG
			}

			temEstado = true
			b.saida.WriteRune(SanitizarRuna(cel.Runa))
		}

		b.saida.WriteString("\x1b[0m")
		if y < b.altura-1 {
			b.saida.WriteByte('\n')
		}
	}

	return b.saida.String()
}

func escreverUint8(sb *strings.Builder, v uint8) {
	if v >= 100 {
		sb.WriteByte('0' + v/100)
		sb.WriteByte('0' + (v/10)%10)
		sb.WriteByte('0' + v%10)
		return
	}
	if v >= 10 {
		sb.WriteByte('0' + v/10)
		sb.WriteByte('0' + v%10)
		return
	}
	sb.WriteByte('0' + v)
}
