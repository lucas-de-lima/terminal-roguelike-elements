package render

import (
	"fmt"
	"math"

	"rogue-like/internal/jogo"
)

type paletaCompositor struct {
	fundoVazio    RGB
	fundoBarra    RGB
	textoBarra    RGB
	acentoBarra   RGB
	chaoEscuro    RGB
	chaoIluminado RGB
	fundoChao     RGB
	parede        RGB
	paredeLuz     RGB
	obstaculo     RGB
	jogador       RGB
}

func paletaPadrao() paletaCompositor {
	return paletaCompositor{
		fundoVazio:    RGB{R: 10, G: 12, B: 18},
		fundoBarra:    RGB{R: 18, G: 22, B: 34},
		textoBarra:    RGB{R: 224, G: 232, B: 245},
		acentoBarra:   RGB{R: 92, G: 214, B: 255},
		chaoEscuro:    RGB{R: 54, G: 62, B: 82},
		chaoIluminado: RGB{R: 112, G: 132, B: 168},
		fundoChao:     RGB{R: 14, G: 17, B: 26},
		parede:        RGB{R: 72, G: 84, B: 112},
		paredeLuz:     RGB{R: 134, G: 152, B: 194},
		obstaculo:     RGB{R: 148, G: 108, B: 74},
		jogador:       RGB{R: 102, G: 240, B: 255},
	}
}

// Compositor traduz o estado read-only do Motor em um frame TrueColor via BufferCelulas.
type Compositor struct {
	buffer *BufferCelulas
	paleta paletaCompositor
}

// NovoCompositor inicializa um compositor com BufferCelulas pre-alocado.
func NovoCompositor(largura, altura int) *Compositor {
	return &Compositor{
		buffer: NovoBufferCelulas(largura, altura),
		paleta: paletaPadrao(),
	}
}

// ComporFrame renderiza a barra superior, o viewport centralizado no jogador e a barra inferior.
func (c *Compositor) ComporFrame(motor *jogo.Motor, largura, altura int, fpsAlvo int) string {
	if largura <= 0 || altura <= 0 {
		return ""
	}
	p := c.paleta
	c.buffer.Redimensionar(largura, altura)
	c.buffer.Limpar(p.fundoVazio)

	mapa := motor.Mapa()
	jogador := motor.Jogador()

	// Barra superior (linha 0).
	c.preencherLinha(0, p.fundoBarra)
	cabecalho := fmt.Sprintf(" TERMINAL ROGUELIKE ELEMENTS | Seed: %d | FPS: %d | Pos: (%02d,%02d) | Passos: %d ",
		motor.Seed(), fpsAlvo, jogador.X, jogador.Y, motor.Passos())
	c.buffer.EscreverTexto(0, 0, cabecalho, p.acentoBarra, p.fundoBarra, EstiloNegrito)

	// Viewport do mapa (linhas 1 .. altura-2).
	alturaViewport := altura - 2
	if alturaViewport > 0 {
		camX := jogador.X - largura/2
		camY := jogador.Y - alturaViewport/2

		for vy := 0; vy < alturaViewport; vy++ {
			my := camY + vy
			telaY := vy + 1
			for vx := 0; vx < largura; vx++ {
				mx := camX + vx
				if mx < 0 || my < 0 || mx >= mapa.Largura || my >= mapa.Altura {
					continue
				}

				if mx == jogador.X && my == jogador.Y {
					c.buffer.DefinirCelula(vx, telaY, '@', p.jogador, p.fundoChao, EstiloNegrito)
					continue
				}

				dx := float64(mx - jogador.X)
				dy := float64(my - jogador.Y)
				dist := math.Sqrt(dx*dx + dy*dy)
				fatorLuz := 1.0 - (dist / 12.0)
				if fatorLuz < 0 {
					fatorLuz = 0
				}

				switch mapa.CelulaEm(mx, my) {
				case jogo.CelulaParede:
					fg := MisturarRGB(p.parede, p.paredeLuz, fatorLuz*0.7)
					c.buffer.DefinirCelula(vx, telaY, '█', fg, p.fundoVazio, EstiloNenhum)
				case jogo.CelulaObstaculo:
					fg := MisturarRGB(p.obstaculo, p.paredeLuz, fatorLuz*0.5)
					c.buffer.DefinirCelula(vx, telaY, '▓', fg, p.fundoChao, EstiloNenhum)
				default:
					fg := MisturarRGB(p.chaoEscuro, p.chaoIluminado, fatorLuz)
					c.buffer.DefinirCelula(vx, telaY, '·', fg, p.fundoChao, EstiloNenhum)
				}
			}
		}
	}

	// Barra inferior (linha altura-1).
	if altura >= 2 {
		c.preencherLinha(altura-1, p.fundoBarra)
		rodape := " [WASD / Setas] Mover  |  [Q / Ctrl+C] Sair  |  Modo Walking Skeleton (US-01) "
		c.buffer.EscreverTexto(0, altura-1, rodape, p.textoBarra, p.fundoBarra, EstiloNenhum)
	}

	return c.buffer.Renderizar()
}

func (c *Compositor) preencherLinha(y int, bg RGB) {
	for x := 0; x < c.buffer.Largura(); x++ {
		c.buffer.DefinirCelula(x, y, ' ', c.paleta.textoBarra, bg, EstiloNenhum)
	}
}
