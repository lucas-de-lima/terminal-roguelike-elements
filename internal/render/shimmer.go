package render

import (
	"math"
	"strings"

	"github.com/lucasb-eyer/go-colorful"

	"rogue-like/internal/jogo"
)

const TamanhoLUTShimmer = 64

// GradienteShimmer mantem uma tabela pre-computada (LUT) de 64 cores 24-bit
// interpoladas no espaco perceptivo HCL via go-colorful para consulta O(1) no hot path.
type GradienteShimmer struct {
	lut [TamanhoLUTShimmer]RGB
}

// NovoGradienteShimmer pre-computa um ciclo continuo de paradas RGB em HCL/Lab.
func NovoGradienteShimmer(paradas ...RGB) GradienteShimmer {
	var g GradienteShimmer
	if len(paradas) == 0 {
		return g
	}
	if len(paradas) == 1 {
		for i := range g.lut {
			g.lut[i] = paradas[0]
		}
		return g
	}

	cores := make([]colorful.Color, len(paradas))
	for i, p := range paradas {
		cores[i] = colorful.Color{
			R: float64(p.R) / 255.0,
			G: float64(p.G) / 255.0,
			B: float64(p.B) / 255.0,
		}
	}

	n := len(cores)
	for i := 0; i < TamanhoLUTShimmer; i++ {
		pos := (float64(i) / float64(TamanhoLUTShimmer)) * float64(n)
		idx := int(pos) % n
		prox := (idx + 1) % n
		frac := pos - math.Floor(pos)
		r, gr, b := cores[idx].BlendHcl(cores[prox], frac).Clamped().RGB255()
		g.lut[i] = RGB{R: r, G: gr, B: b}
	}
	return g
}

// Amostrar consulta a LUT em O(1) usando fase espacial + temporal (efeito onda ultrathink).
func (g *GradienteShimmer) Amostrar(x, y int, tempoSeg, velocidade float64) RGB {
	fase := float64(x)*0.075 + float64(y)*0.11 + tempoSeg*velocidade
	fase = fase - math.Floor(fase)
	idx := int(fase*float64(TamanhoLUTShimmer)) & (TamanhoLUTShimmer - 1)
	return g.lut[idx]
}

// ShimmerUltrathink cria o gradiente assinatura 24-bit animado estilo ultrathink.
func ShimmerUltrathink() GradienteShimmer {
	return NovoGradienteShimmer(
		RGB{R: 255, G: 96, B: 214},  // magenta vivo
		RGB{R: 92, G: 224, B: 255},  // ciano eletrico
		RGB{R: 162, G: 112, B: 255}, // violeta arcano
		RGB{R: 255, G: 204, B: 92},  // dourado luminoso
	)
}

// ShimmerLava cria o gradiente animado para rios e poços de lava na Forja Abissal.
func ShimmerLava() GradienteShimmer {
	return NovoGradienteShimmer(
		RGB{R: 186, G: 42, B: 18},
		RGB{R: 245, G: 112, B: 24},
		RGB{R: 255, G: 204, B: 68},
		RGB{R: 224, G: 72, B: 20},
	)
}

// ShimmerMiasma cria o gradiente animado para nevoa toxica no Pantano Miasmatico.
func ShimmerMiasma() GradienteShimmer {
	return NovoGradienteShimmer(
		RGB{R: 48, G: 164, B: 88},
		RGB{R: 138, G: 232, B: 74},
		RGB{R: 42, G: 196, B: 152},
		RGB{R: 84, G: 212, B: 96},
	)
}

// ShimmerGlacial cria o gradiente animado para aguas geladas e cristais na Cripta Glacial.
func ShimmerGlacial() GradienteShimmer {
	return NovoGradienteShimmer(
		RGB{R: 72, G: 188, B: 242},
		RGB{R: 168, G: 238, B: 255},
		RGB{R: 116, G: 146, B: 255},
		RGB{R: 92, G: 214, B: 248},
	)
}

// ShimmerPortal cria o gradiente arcano animado para portais de descida.
func ShimmerPortal() GradienteShimmer {
	return NovoGradienteShimmer(
		RGB{R: 112, G: 84, B: 255},
		RGB{R: 76, G: 226, B: 255},
		RGB{R: 236, G: 96, B: 255},
	)
}

// EscreverTextoShimmer escreve texto no BufferCelulas aplicando shimmer 24-bit por coluna.
func EscreverTextoShimmer(buf *BufferCelulas, x, y int, texto string, grad *GradienteShimmer, bg RGB, estilo Estilo, tempoSeg float64) {
	if y < 0 || y >= buf.Altura() {
		return
	}
	col := x
	for _, r := range texto {
		if col >= buf.Largura() {
			break
		}
		if col >= 0 {
			fg := grad.Amostrar(col, y, tempoSeg, 0.7)
			buf.DefinirCelula(col, y, r, fg, bg, estilo)
		}
		col++
	}
}

// RenderizarTextoShimmerANSI serializa uma linha de texto com shimmer 24-bit sanitizado
// para cabecalhos em telas/modais pausados (Menu, Vitoria, Game Over).
func RenderizarTextoShimmerANSI(texto string, grad *GradienteShimmer, tempoSeg float64) string {
	if grad == nil {
		padrao := ShimmerUltrathink()
		grad = &padrao
	}
	var sb strings.Builder
	sb.Grow(len(texto) * 24)
	sb.WriteString("\x1b[1m")
	col := 0
	for _, r := range texto {
		fg := grad.Amostrar(col, 0, tempoSeg, 0.85)
		sb.WriteString("\x1b[38;2;")
		escreverUint8(&sb, fg.R)
		sb.WriteByte(';')
		escreverUint8(&sb, fg.G)
		sb.WriteByte(';')
		escreverUint8(&sb, fg.B)
		sb.WriteByte('m')
		sb.WriteRune(SanitizarRuna(r))
		col++
	}
	sb.WriteString("\x1b[0m")
	return sb.String()
}

// CorElemento retorna a cor 24-bit assinatura de cada um dos 5 elementos.
func CorElemento(id jogo.ElementoID) RGB {
	switch id {
	case jogo.ElementoVento:
		return RGB{R: 126, G: 242, B: 196}
	case jogo.ElementoRaio:
		return RGB{R: 255, G: 224, B: 92}
	case jogo.ElementoTerra:
		return RGB{R: 214, G: 162, B: 96}
	case jogo.ElementoAgua:
		return RGB{R: 96, G: 198, B: 255}
	default:
		return RGB{R: 255, G: 112, B: 68}
	}
}

// ShimmerElemento retorna o gradiente animado 24-bit correspondente ao elemento escolhido.
func ShimmerElemento(id jogo.ElementoID) GradienteShimmer {
	switch id {
	case jogo.ElementoVento:
		return NovoGradienteShimmer(
			RGB{R: 88, G: 228, B: 176},
			RGB{R: 186, G: 255, B: 232},
			RGB{R: 72, G: 198, B: 214},
		)
	case jogo.ElementoRaio:
		return NovoGradienteShimmer(
			RGB{R: 255, G: 214, B: 68},
			RGB{R: 255, G: 250, B: 184},
			RGB{R: 164, G: 132, B: 255},
		)
	case jogo.ElementoTerra:
		return NovoGradienteShimmer(
			RGB{R: 182, G: 124, B: 66},
			RGB{R: 236, G: 188, B: 108},
			RGB{R: 138, G: 168, B: 92},
		)
	case jogo.ElementoAgua:
		return ShimmerGlacial()
	default:
		return ShimmerLava()
	}
}
