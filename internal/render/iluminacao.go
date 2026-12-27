package render

import (
	"math"

	"rogue-like/internal/jogo"
)

const (
	FatorLuzExplorado  = 0.24
	FatorLuzBordaVisao = 0.36
)

// RaioComPulso aplica uma oscilacao sutil de tocha/aura elemental ao raio de visao.
func RaioComPulso(raioBase, tempoSeg float64) float64 {
	return raioBase + math.Sin(tempoSeg*4.1)*0.30 + math.Sin(tempoSeg*9.3)*0.12
}

// CalcularFatorLuz calcula o decaimento radial suave (0..1) a partir da distancia ao jogador.
func CalcularFatorLuz(dx, dy int, raioEfetivo float64) float64 {
	if raioEfetivo <= 0 {
		return 0
	}
	dist := math.Sqrt(float64(dx*dx + dy*dy))
	if dist >= raioEfetivo {
		return 0
	}
	t := 1.0 - (dist / raioEfetivo)
	return t * t
}

// AplicarIluminacao modula uma cor 24-bit conforme o estado de nevoa de guerra e falloff radial.
// Usa interpolacao linear RGB em O(1) para manter o hot loop abaixo de 2ms/frame.
func AplicarIluminacao(cor RGB, vis jogo.EstadoVisibilidade, fatorLuz float64, corAmbiente RGB) RGB {
	switch vis {
	case jogo.VisibilidadeOculta:
		return corAmbiente
	case jogo.VisibilidadeExplorada:
		return misturarLinearRGB(corAmbiente, cor, FatorLuzExplorado)
	case jogo.VisibilidadeVisivel:
		if fatorLuz < 0 {
			fatorLuz = 0
		}
		if fatorLuz > 1 {
			fatorLuz = 1
		}
		intensidade := FatorLuzBordaVisao + (1.0-FatorLuzBordaVisao)*fatorLuz
		return misturarLinearRGB(corAmbiente, cor, intensidade)
	default:
		return corAmbiente
	}
}

func misturarLinearRGB(a, b RGB, t float64) RGB {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	inv := 1.0 - t
	return RGB{
		R: uint8(float64(a.R)*inv + float64(b.R)*t + 0.5),
		G: uint8(float64(a.G)*inv + float64(b.G)*t + 0.5),
		B: uint8(float64(a.B)*inv + float64(b.B)*t + 0.5),
	}
}
