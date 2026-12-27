package render

import (
	"fmt"
	"math"
	"time"
	"unicode/utf8"

	"rogue-like/internal/jogo"
)

const (
	LimiteParticulas       = 512
	LimiteTextosFlutuantes = 64
)

// Particula representa uma particula visual leve com vida finita em coordenadas do mapa.
type Particula struct {
	X           float64
	Y           float64
	VX          float64
	VY          float64
	Vida        float64
	VidaMax     float64
	Cor         RGB
	IndiceGlifo uint8
}

// TextoFlutuante representa um numero de dano ou cura que sobe e desaparece suavemente.
type TextoFlutuante struct {
	X       float64
	Y       float64
	Texto   string
	Cor     RGB
	Negrito bool
	Vida    float64
	VidaMax float64
}

// SistemaVFX gerencia particulas Braille/geometricas (pool <= 512), dano flutuante,
// screen shake e hitstop de forma deterministica e sem alocacoes no hot loop.
type SistemaVFX struct {
	particulas             [LimiteParticulas]Particula
	ativas                 int
	textos                 [LimiteTextosFlutuantes]TextoFlutuante
	textosAtivos           int
	shakeTempo             float64
	shakeDuracao           float64
	shakeIntensidade       float64
	hitstopRestante        time.Duration
	ModoFallbackGeometrico bool
	estadoRNG              uint64
}

// NovoSistemaVFX cria um gerenciador VFX pre-alocado com teto rigido de 512 particulas.
func NovoSistemaVFX(fallbackGeometrico bool) *SistemaVFX {
	return &SistemaVFX{
		ModoFallbackGeometrico: fallbackGeometrico,
		estadoRNG:              0x9E3779B97F4A7C15,
	}
}

func (v *SistemaVFX) proxFloat() float64 {
	// Xorshift64 local (zero mutacao global, O(1)).
	x := v.estadoRNG
	if x == 0 {
		x = 0x9E3779B97F4A7C15
	}
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	v.estadoRNG = x
	return float64(x&0xFFFFFF) / float64(0x1000000)
}

// ProcessarEventos converte o Event Stream tipado de internal/jogo em VFX imediatos.
func (v *SistemaVFX) ProcessarEventos(eventos []jogo.Evento) {
	for _, ev := range eventos {
		switch ev.Tipo {
		case jogo.EventoAtaqueExecutado:
			cor := CorElemento(ev.Elemento)
			v.emitirTrilha(ev.OrigemX, ev.OrigemY, ev.X, ev.Y, cor, 8)

		case jogo.EventoDanoCausado:
			corElem := CorElemento(ev.Elemento)
			qtd := 8
			if ev.Critico {
				qtd = 18
				v.dispararShake(0.14, 1.3)
				v.dispararHitstop(50 * time.Millisecond)
			}
			v.emitirExplosao(float64(ev.X), float64(ev.Y), corElem, qtd, 5.5)

			texto, corTxt, negrito := formatarDanoFlutuante(ev)
			v.adicionarTexto(float64(ev.X), float64(ev.Y)-0.4, texto, corTxt, negrito, 0.85)

		case jogo.EventoEfeitoElemental:
			cor := CorElemento(ev.Elemento)
			v.emitirExplosao(float64(ev.X), float64(ev.Y), cor, 10, 4.0)

		case jogo.EventoInimigoAbatido:
			cor := CorElemento(ev.Elemento)
			v.emitirExplosao(float64(ev.X), float64(ev.Y), cor, 24, 7.5)
			v.dispararShake(0.18, 1.7)
			v.dispararHitstop(55 * time.Millisecond)

		case jogo.EventoDanoRecebido:
			corSangue := RGB{R: 255, G: 84, B: 98}
			v.emitirExplosao(float64(ev.X), float64(ev.Y), corSangue, 14, 5.0)
			v.adicionarTexto(float64(ev.X), float64(ev.Y)-0.4, fmt.Sprintf("-%d", ev.Valor), corSangue, true, 0.90)
			v.dispararShake(0.16, 1.5)
			v.dispararHitstop(45 * time.Millisecond)

		case jogo.EventoDanoPerigo:
			corPerigo := RGB{R: 255, G: 132, B: 64}
			v.emitirExplosao(float64(ev.X), float64(ev.Y), corPerigo, 8, 3.5)
			v.adicionarTexto(float64(ev.X), float64(ev.Y)-0.4, fmt.Sprintf("-%d", ev.Valor), corPerigo, false, 0.80)
			v.dispararShake(0.10, 1.0)

		case jogo.EventoCura:
			corCura := RGB{R: 88, G: 246, B: 148}
			v.emitirExplosao(float64(ev.X), float64(ev.Y), corCura, 12, 3.2)
			v.adicionarTexto(float64(ev.X), float64(ev.Y)-0.5, fmt.Sprintf("+%d", ev.Valor), corCura, true, 0.95)

		case jogo.EventoBauAberto:
			corOuro := RGB{R: 255, G: 214, B: 84}
			v.emitirExplosao(float64(ev.X), float64(ev.Y), corOuro, 16, 4.5)
			v.adicionarTexto(float64(ev.X), float64(ev.Y)-0.5, fmt.Sprintf("+$%d", ev.Valor), corOuro, true, 0.95)

		case jogo.EventoCristalColetado:
			corCristal := CorElemento(ev.Elemento)
			v.emitirExplosao(float64(ev.X), float64(ev.Y), corCristal, 14, 4.2)
			v.adicionarTexto(float64(ev.X), float64(ev.Y)-0.5, fmt.Sprintf("+%dXP +$%d", jogo.XPCristal, ev.Valor), corCristal, true, 0.95)

		case jogo.EventoSubiuNivel, jogo.EventoPortalAberto:
			corArcano := RGB{R: 132, G: 224, B: 255}
			v.emitirExplosao(float64(ev.X), float64(ev.Y), corArcano, 22, 6.0)
		}
	}
}

func formatarDanoFlutuante(ev jogo.Evento) (string, RGB, bool) {
	if ev.Critico {
		return fmt.Sprintf("!%d!", ev.Valor), RGB{R: 255, G: 214, B: 74}, true
	}
	if ev.MultiplicadorElem > 1.05 {
		return fmt.Sprintf("▲%d", ev.Valor), CorElemento(ev.Elemento), true
	}
	if ev.MultiplicadorElem > 0 && ev.MultiplicadorElem < 0.95 {
		return fmt.Sprintf("▼%d", ev.Valor), RGB{R: 148, G: 162, B: 184}, false
	}
	return fmt.Sprintf("%d", ev.Valor), RGB{R: 242, G: 245, B: 252}, false
}

func (v *SistemaVFX) emitirExplosao(x, y float64, cor RGB, qtd int, velMax float64) {
	for i := 0; i < qtd; i++ {
		if v.ativas >= LimiteParticulas {
			return
		}
		ang := v.proxFloat() * 2.0 * math.Pi
		vel := 1.2 + v.proxFloat()*velMax
		vida := 0.22 + v.proxFloat()*0.38
		v.particulas[v.ativas] = Particula{
			X:           x,
			Y:           y,
			VX:          math.Cos(ang) * vel,
			VY:          math.Sin(ang) * vel,
			Vida:        vida,
			VidaMax:     vida,
			Cor:         cor,
			IndiceGlifo: uint8(v.proxFloat() * 8),
		}
		v.ativas++
	}
}

func (v *SistemaVFX) emitirTrilha(x0, y0, x1, y1 int, cor RGB, qtd int) {
	for i := 0; i < qtd; i++ {
		if v.ativas >= LimiteParticulas {
			return
		}
		t := float64(i+1) / float64(qtd+1)
		px := float64(x0) + float64(x1-x0)*t + (v.proxFloat()-0.5)*0.4
		py := float64(y0) + float64(y1-y0)*t + (v.proxFloat()-0.5)*0.4
		vida := 0.16 + v.proxFloat()*0.20
		v.particulas[v.ativas] = Particula{
			X:           px,
			Y:           py,
			VX:          (v.proxFloat() - 0.5) * 1.4,
			VY:          (v.proxFloat() - 0.5) * 1.4,
			Vida:        vida,
			VidaMax:     vida,
			Cor:         cor,
			IndiceGlifo: uint8(v.proxFloat() * 8),
		}
		v.ativas++
	}
}

func (v *SistemaVFX) adicionarTexto(x, y float64, texto string, cor RGB, negrito bool, vida float64) {
	tf := TextoFlutuante{
		X:       x,
		Y:       y,
		Texto:   texto,
		Cor:     cor,
		Negrito: negrito,
		Vida:    vida,
		VidaMax: vida,
	}
	if v.textosAtivos < LimiteTextosFlutuantes {
		v.textos[v.textosAtivos] = tf
		v.textosAtivos++
		return
	}
	// Substitui o mais antigo mantendo teto rigido.
	v.textos[0] = tf
}

func (v *SistemaVFX) dispararShake(duracaoSeg, intensidade float64) {
	if duracaoSeg > v.shakeTempo {
		v.shakeTempo = duracaoSeg
		v.shakeDuracao = duracaoSeg
	}
	if intensidade > v.shakeIntensidade {
		v.shakeIntensidade = intensidade
	}
}

func (v *SistemaVFX) dispararHitstop(dur time.Duration) {
	if dur > v.hitstopRestante {
		v.hitstopRestante = dur
	}
}

// Atualizar avanca particulas, textos flutuantes, screen shake e hitstop.
func (v *SistemaVFX) Atualizar(dt time.Duration) {
	if dt < 0 {
		dt = 0
	}
	if dt > jogo.DtMaximo {
		dt = jogo.DtMaximo
	}

	if v.hitstopRestante > 0 {
		v.hitstopRestante -= dt
		if v.hitstopRestante < 0 {
			v.hitstopRestante = 0
		}
	}

	dtSec := dt.Seconds()
	if v.shakeTempo > 0 {
		v.shakeTempo -= dtSec
		if v.shakeTempo <= 0 {
			v.shakeTempo = 0
			v.shakeIntensidade = 0
		}
	}

	// Swap-remove O(1) em particulas expiradas.
	for i := 0; i < v.ativas; {
		p := &v.particulas[i]
		p.X += p.VX * dtSec
		p.Y += p.VY * dtSec
		p.Vida -= dtSec
		if p.Vida <= 0 {
			v.ativas--
			v.particulas[i] = v.particulas[v.ativas]
			continue
		}
		i++
	}

	// Swap-remove O(1) em textos flutuantes expirados.
	for i := 0; i < v.textosAtivos; {
		tf := &v.textos[i]
		tf.Y -= 2.4 * dtSec
		tf.Vida -= dtSec
		if tf.Vida <= 0 {
			v.textosAtivos--
			v.textos[i] = v.textos[v.textosAtivos]
			continue
		}
		i++
	}
}

// HitstopAtivo indica se o breve congelamento tatil de impacto esta ativo.
func (v *SistemaVFX) HitstopAtivo() bool {
	return v.hitstopRestante > 0
}

// OffsetShake retorna o deslocamento inteiro seguro de camera para o frame atual.
func (v *SistemaVFX) OffsetShake(tempoSeg float64) (dx, dy int) {
	if v.shakeTempo <= 0 || v.shakeDuracao <= 0 {
		return 0, 0
	}
	decaimento := v.shakeTempo / v.shakeDuracao
	amp := v.shakeIntensidade * decaimento
	dx = int(math.Round(math.Sin(tempoSeg*75.0) * amp))
	dy = int(math.Round(math.Cos(tempoSeg*92.0) * amp * 0.6))
	if dx > 2 {
		dx = 2
	} else if dx < -2 {
		dx = -2
	}
	if dy > 1 {
		dy = 1
	} else if dy < -1 {
		dy = -1
	}
	return dx, dy
}

// ContagemParticulas retorna a quantidade atual de particulas ativas (sempre <= 512).
func (v *SistemaVFX) ContagemParticulas() int {
	return v.ativas
}

// ContagemTextos retorna a quantidade atual de textos flutuantes ativos.
func (v *SistemaVFX) ContagemTextos() int {
	return v.textosAtivos
}

// TextosAtivos retorna uma fatia somente leitura dos textos flutuantes ativos.
func (v *SistemaVFX) TextosAtivos() []TextoFlutuante {
	return v.textos[:v.textosAtivos]
}

// Renderizar desenha particulas e numeros flutuantes estritamente dentro do viewport do mapa.
func (v *SistemaVFX) Renderizar(buf *BufferCelulas, camX, camY, largura, alturaViewport int, bgAmbiente RGB) {
	if buf == nil || largura <= 0 || alturaViewport <= 0 {
		return
	}

	glifosBraille := [8]rune{'⠁', '⠃', '⠇', '⠏', '⠟', '⠿', '⣿', '⠂'}
	glifosGeo := [4]rune{'·', '∙', '•', '✦'}

	// 1) Particulas (Braille ou fallback geometrico).
	for i := 0; i < v.ativas; i++ {
		p := &v.particulas[i]
		vx := int(math.Round(p.X)) - camX
		vy := int(math.Round(p.Y)) - camY
		if vx < 0 || vx >= largura || vy < 0 || vy >= alturaViewport {
			continue
		}
		frac := p.Vida / p.VidaMax
		if frac < 0.15 {
			frac = 0.15
		}
		cor := misturarLinearRGB(bgAmbiente, p.Cor, frac)

		var runa rune
		if v.ModoFallbackGeometrico {
			idx := int(frac * 3.99)
			if idx < 0 {
				idx = 0
			}
			if idx > 3 {
				idx = 3
			}
			runa = glifosGeo[idx]
		} else {
			runa = glifosBraille[p.IndiceGlifo&7]
		}

		telaY := vy + 1
		bgAtual := buf.CelulaEm(vx, telaY).BG
		buf.DefinirCelula(vx, telaY, runa, cor, bgAtual, EstiloNegrito)
	}

	// 2) Numeros de dano/cura flutuantes.
	for i := 0; i < v.textosAtivos; i++ {
		tf := &v.textos[i]
		vx := int(math.Round(tf.X)) - camX - utf8.RuneCountInString(tf.Texto)/2
		vy := int(math.Round(tf.Y)) - camY
		if vy < 0 || vy >= alturaViewport {
			continue
		}
		frac := tf.Vida / tf.VidaMax
		if frac < 0.25 {
			frac = 0.25
		}
		cor := misturarLinearRGB(bgAmbiente, tf.Cor, frac)
		estilo := EstiloNenhum
		if tf.Negrito {
			estilo = EstiloNegrito
		}
		telaY := vy + 1
		col := vx
		for _, r := range tf.Texto {
			if col >= 0 && col < largura {
				bgAtual := buf.CelulaEm(col, telaY).BG
				buf.DefinirCelula(col, telaY, r, cor, bgAtual, estilo)
			}
			col++
		}
	}
}
