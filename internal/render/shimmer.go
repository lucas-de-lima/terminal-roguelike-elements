package render

import (
	"math"

	"github.com/lucasb-eyer/go-colorful"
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
