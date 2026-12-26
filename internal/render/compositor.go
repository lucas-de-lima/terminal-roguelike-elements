package render

import (
	"fmt"
	"math"
	"time"

	"rogue-like/internal/jogo"
)

type paletaBioma struct {
	ambiente    RGB
	fundoChao   RGB
	chao        RGB
	parede      RGB
	obstaculo   RGB
	glifoPerigo rune
	glifoCristal rune
	shimmerPerigo  GradienteShimmer
	shimmerCristal GradienteShimmer
}

type paletaHUD struct {
	fundoBarra    RGB
	textoBarra    RGB
	textoDiscreto RGB
	hpCheio       RGB
	hpVazio       RGB
	bau           RGB
	boss          RGB
}

func paletasBiomasPadrao() [jogo.TotalAndares]paletaBioma {
	shimmerLava := ShimmerLava()
	shimmerMiasma := ShimmerMiasma()
	shimmerGlacial := ShimmerGlacial()

	return [jogo.TotalAndares]paletaBioma{
		jogo.BiomaForjaAbissal: {
			ambiente:       RGB{R: 12, G: 8, B: 10},
			fundoChao:      RGB{R: 22, G: 14, B: 16},
			chao:           RGB{R: 118, G: 88, B: 82},
			parede:         RGB{R: 148, G: 84, B: 68},
			obstaculo:      RGB{R: 176, G: 112, B: 74},
			glifoPerigo:    '≈',
			glifoCristal:   '◆',
			shimmerPerigo:  shimmerLava,
			shimmerCristal: shimmerLava,
		},
		jogo.BiomaPantanoMiasmatico: {
			ambiente:       RGB{R: 8, G: 13, B: 10},
			fundoChao:      RGB{R: 13, G: 22, B: 17},
			chao:           RGB{R: 82, G: 116, B: 88},
			parede:         RGB{R: 72, G: 124, B: 92},
			obstaculo:      RGB{R: 116, G: 102, B: 68},
			glifoPerigo:    '~',
			glifoCristal:   '✦',
			shimmerPerigo:  shimmerMiasma,
			shimmerCristal: shimmerMiasma,
		},
		jogo.BiomaCriptaGlacial: {
			ambiente:       RGB{R: 8, G: 11, B: 18},
			fundoChao:      RGB{R: 14, G: 20, B: 32},
			chao:           RGB{R: 104, G: 132, B: 164},
			parede:         RGB{R: 118, G: 158, B: 204},
			obstaculo:      RGB{R: 142, G: 186, B: 224},
			glifoPerigo:    '≈',
			glifoCristal:   '◆',
			shimmerPerigo:  shimmerGlacial,
			shimmerCristal: shimmerGlacial,
		},
	}
}

func paletaHUDPadrao() paletaHUD {
	return paletaHUD{
		fundoBarra:    RGB{R: 16, G: 19, B: 30},
		textoBarra:    RGB{R: 226, G: 234, B: 248},
		textoDiscreto: RGB{R: 142, G: 156, B: 182},
		hpCheio:       RGB{R: 88, G: 226, B: 138},
		hpVazio:       RGB{R: 58, G: 66, B: 84},
		bau:           RGB{R: 255, G: 214, B: 86},
		boss:          RGB{R: 255, G: 84, B: 106},
	}
}

// Compositor traduz o estado read-only do Motor em um frame TrueColor via BufferCelulas.
type Compositor struct {
	buffer            *BufferCelulas
	paletas           [jogo.TotalAndares]paletaBioma
	hud               paletaHUD
	shimmerUltrathink GradienteShimmer
	shimmerPortal     GradienteShimmer
}

// NovoCompositor inicializa um compositor com BufferCelulas e LUTs de shimmer pre-alocados.
func NovoCompositor(largura, altura int) *Compositor {
	return &Compositor{
		buffer:            NovoBufferCelulas(largura, altura),
		paletas:           paletasBiomasPadrao(),
		hud:               paletaHUDPadrao(),
		shimmerUltrathink: ShimmerUltrathink(),
		shimmerPortal:     ShimmerPortal(),
	}
}

// ComporFrame renderiza a barra HUD superior, o viewport iluminado com nevoa e shimmer, e o rodape.
func (c *Compositor) ComporFrame(motor *jogo.Motor, largura, altura int, fpsAlvo int, tempoVisual time.Duration) string {
	if largura <= 0 || altura <= 0 {
		return ""
	}
	c.buffer.Redimensionar(largura, altura)

	mapa := motor.Mapa()
	jogador := motor.Jogador()
	tempoSeg := tempoVisual.Seconds()

	idxBioma := int(mapa.Bioma)
	if idxBioma < 0 || idxBioma >= len(c.paletas) {
		idxBioma = 0
	}
	pb := &c.paletas[idxBioma]

	c.buffer.Limpar(pb.ambiente)

	// HUD compacto superior (linha 0) direto no BufferCelulas.
	c.renderizarHUDSuperior(motor, fpsAlvo, tempoSeg)

	// Viewport do mapa (linhas 1 .. altura-2) com iluminacao radial e nevoa de guerra.
	alturaViewport := altura - 2
	if alturaViewport > 0 {
		camX := jogador.X - largura/2
		camY := jogador.Y - alturaViewport/2
		raioEfetivo := RaioComPulso(float64(jogo.RaioVisaoPadrao), tempoSeg)

		for vy := 0; vy < alturaViewport; vy++ {
			my := camY + vy
			telaY := vy + 1
			if my < 0 || my >= mapa.Altura {
				continue
			}
			for vx := 0; vx < largura; vx++ {
				mx := camX + vx
				if mx < 0 || mx >= mapa.Largura {
					continue
				}

				vis := mapa.VisibilidadeEm(mx, my)
				if vis == jogo.VisibilidadeOculta {
					continue
				}

				if mx == jogador.X && my == jogador.Y {
					corJog := CorElemento(jogador.Elemento)
					c.buffer.DefinirCelula(vx, telaY, '@', corJog, pb.fundoChao, EstiloNegrito)
					continue
				}

				var fatorLuz float64
				if vis == jogo.VisibilidadeVisivel {
					fatorLuz = CalcularFatorLuz(mx-jogador.X, my-jogador.Y, raioEfetivo)
				}

				// Destaque visual para o ponto do Boss quando visivel.
				if vis == jogo.VisibilidadeVisivel && mx == mapa.BossPonto.X && my == mapa.BossPonto.Y {
					fgBoss := AplicarIluminacao(c.hud.boss, vis, fatorLuz, pb.ambiente)
					c.buffer.DefinirCelula(vx, telaY, '❖', fgBoss, pb.fundoChao, EstiloNegrito)
					continue
				}

				cel := mapa.CelulaEm(mx, my)
				runa, fgBase, bgBase, estilo := c.resolverCelula(cel, mx, my, vis, pb, tempoSeg)

				fg := AplicarIluminacao(fgBase, vis, fatorLuz, pb.ambiente)
				bg := pb.ambiente
				if bgBase != pb.ambiente {
					bg = AplicarIluminacao(bgBase, vis, fatorLuz*0.65, pb.ambiente)
				}
				c.buffer.DefinirCelula(vx, telaY, runa, fg, bg, estilo)
			}
		}

		// Renderizar celulas telegrafadas (aviso pulsante de ataque inimigo) e inimigos vivos visiveis.
		c.renderizarTelegrafiasEInimigos(motor, camX, camY, largura, alturaViewport, pb, tempoSeg)
	}

	// Rodape discreto (linha altura-1).
	if altura >= 2 {
		c.renderizarHUDInferior(motor, altura-1)
	}

	return c.buffer.Renderizar()
}

func (c *Compositor) resolverCelula(cel jogo.TipoCelula, mx, my int, vis jogo.EstadoVisibilidade, pb *paletaBioma, tempoSeg float64) (rune, RGB, RGB, Estilo) {
	switch cel {
	case jogo.CelulaParede:
		return '█', pb.parede, pb.ambiente, EstiloNenhum
	case jogo.CelulaObstaculo:
		return '▓', pb.obstaculo, pb.fundoChao, EstiloNenhum
	case jogo.CelulaPerigo:
		if vis == jogo.VisibilidadeVisivel {
			return pb.glifoPerigo, pb.shimmerPerigo.Amostrar(mx, my, tempoSeg, 0.55), pb.fundoChao, EstiloNenhum
		}
		return pb.glifoPerigo, pb.shimmerPerigo.Amostrar(mx, my, 0, 0), pb.ambiente, EstiloNenhum
	case jogo.CelulaCristal:
		if vis == jogo.VisibilidadeVisivel {
			return pb.glifoCristal, pb.shimmerCristal.Amostrar(mx, my, tempoSeg, 0.85), pb.fundoChao, EstiloNegrito
		}
		return pb.glifoCristal, pb.shimmerCristal.Amostrar(mx, my, 0, 0), pb.ambiente, EstiloNenhum
	case jogo.CelulaBau:
		return '■', c.hud.bau, pb.fundoChao, EstiloNegrito
	case jogo.CelulaPortal:
		if vis == jogo.VisibilidadeVisivel {
			return '◈', c.shimmerPortal.Amostrar(mx, my, tempoSeg, 1.1), pb.fundoChao, EstiloNegrito
		}
		return '◈', c.shimmerPortal.Amostrar(mx, my, 0, 0), pb.ambiente, EstiloNenhum
	default:
		return '·', pb.chao, pb.fundoChao, EstiloNenhum
	}
}

func (c *Compositor) renderizarHUDSuperior(motor *jogo.Motor, fpsAlvo int, tempoSeg float64) {
	c.preencherLinha(0, c.hud.fundoBarra)

	mapa := motor.Mapa()
	jogador := motor.Jogador()

	col := 1
	tagAndar := fmt.Sprintf("[%d/%d] ", motor.AndarAtual(), jogo.TotalAndares)
	c.buffer.EscreverTexto(col, 0, tagAndar, c.hud.textoBarra, c.hud.fundoBarra, EstiloNegrito)
	col += len([]rune(tagAndar))

	nomeBioma := mapa.Bioma.Nome()
	EscreverTextoShimmer(c.buffer, col, 0, nomeBioma, &c.shimmerUltrathink, c.hud.fundoBarra, EstiloNegrito, tempoSeg)
	col += len([]rune(nomeBioma)) + 2

	// Barra de HP compacta.
	c.buffer.EscreverTexto(col, 0, "HP ", c.hud.textoDiscreto, c.hud.fundoBarra, EstiloNenhum)
	col += 3

	const larguraBarraHP = 10
	cheios := 0
	if jogador.HPMax > 0 && jogador.HP > 0 {
		cheios = (jogador.HP * larguraBarraHP) / jogador.HPMax
		if cheios > larguraBarraHP {
			cheios = larguraBarraHP
		}
	}
	for i := 0; i < larguraBarraHP; i++ {
		if i < cheios {
			c.buffer.DefinirCelula(col+i, 0, '█', c.hud.hpCheio, c.hud.fundoBarra, EstiloNenhum)
		} else {
			c.buffer.DefinirCelula(col+i, 0, '░', c.hud.hpVazio, c.hud.fundoBarra, EstiloNenhum)
		}
	}
	col += larguraBarraHP + 1

	hpTxt := fmt.Sprintf("%d/%d", jogador.HP, jogador.HPMax)
	c.buffer.EscreverTexto(col, 0, hpTxt, c.hud.textoBarra, c.hud.fundoBarra, EstiloNenhum)
	col += len([]rune(hpTxt)) + 2

	// Bussola direcional para o Boss (setas 1-coluna deterministas).
	seta, dist := bussolaBoss(jogador.X, jogador.Y, mapa.BossPonto.X, mapa.BossPonto.Y)
	bossTxt := fmt.Sprintf("Boss: %c %dm", seta, dist)
	c.buffer.EscreverTexto(col, 0, bossTxt, c.hud.boss, c.hud.fundoBarra, EstiloNegrito)

	// FPS alinhado a direita.
	fpsTxt := fmt.Sprintf("FPS:%d ", fpsAlvo)
	fpsCol := c.buffer.Largura() - len([]rune(fpsTxt))
	if fpsCol > col+len([]rune(bossTxt))+1 {
		c.buffer.EscreverTexto(fpsCol, 0, fpsTxt, c.hud.textoDiscreto, c.hud.fundoBarra, EstiloNenhum)
	}
}

func (c *Compositor) renderizarTelegrafiasEInimigos(motor *jogo.Motor, camX, camY, largura, alturaViewport int, pb *paletaBioma, tempoSeg float64) {
	mapa := motor.Mapa()
	jogador := motor.Jogador()
	inimigos := motor.Inimigos()

	pulso := 0.5 + 0.5*math.Sin(tempoSeg*14.0)
	bgTelegrafia := RGB{
		R: uint8(130 + pulso*95),
		G: uint8(18 + pulso*24),
		B: uint8(28 + pulso*22),
	}
	fgTelegrafia := RGB{R: 255, G: 215, B: 140}

	// 1) Celulas telegrafadas desenhadas antes dos inimigos/jogador para maxima legibilidade.
	for i := range inimigos {
		in := &inimigos[i]
		if !in.Vivo || in.EstadoIA != jogo.EstadoIATelegrafia {
			continue
		}
		for _, p := range in.CelulasTelegrafadas {
			if mapa.VisibilidadeEm(p.X, p.Y) != jogo.VisibilidadeVisivel {
				continue
			}
			vx := p.X - camX
			vy := p.Y - camY
			if vx < 0 || vx >= largura || vy < 0 || vy >= alturaViewport {
				continue
			}
			if p.X == jogador.X && p.Y == jogador.Y {
				c.buffer.DefinirCelula(vx, vy+1, '@', CorElemento(jogador.Elemento), bgTelegrafia, EstiloNegrito)
			} else {
				c.buffer.DefinirCelula(vx, vy+1, '×', fgTelegrafia, bgTelegrafia, EstiloNegrito)
			}
		}
	}

	// 2) Inimigos vivos visiveis (glifos 1-coluna deterministas por tier, zero emojis).
	for i := range inimigos {
		in := &inimigos[i]
		if !in.Vivo {
			continue
		}
		if mapa.VisibilidadeEm(in.X, in.Y) != jogo.VisibilidadeVisivel {
			continue
		}
		vx := in.X - camX
		vy := in.Y - camY
		if vx < 0 || vx >= largura || vy < 0 || vy >= alturaViewport {
			continue
		}
		glifo := 'e'
		estilo := EstiloNenhum
		cor := CorElemento(in.Elemento)
		switch in.Tier {
		case jogo.TierMiniBoss:
			glifo = 'M'
			estilo = EstiloNegrito
		case jogo.TierBoss:
			glifo = 'B'
			estilo = EstiloNegrito
			cor = c.hud.boss
		}
		c.buffer.DefinirCelula(vx, vy+1, glifo, cor, pb.fundoChao, estilo)
	}
}

func (c *Compositor) renderizarHUDInferior(motor *jogo.Motor, y int) {
	c.preencherLinha(y, c.hud.fundoBarra)
	j := motor.Jogador()
	habStatus := func(slot int) string {
		cd := j.CooldownHabilidades[slot]
		if cd <= 0 {
			return fmt.Sprintf("[%d]", slot+1)
		}
		return fmt.Sprintf("[%d:%.0fs]", slot+1, math.Ceil(cd.Seconds()))
	}
	rodape := fmt.Sprintf(" %s | [Espaço]Atq %s%s%s [H]x%d | [Q]Sair ",
		j.Titulo, habStatus(0), habStatus(1), habStatus(2), j.Pocoes)
	c.buffer.EscreverTexto(0, y, rodape, c.hud.textoDiscreto, c.hud.fundoBarra, EstiloNenhum)
}

func (c *Compositor) preencherLinha(y int, bg RGB) {
	for x := 0; x < c.buffer.Largura(); x++ {
		c.buffer.DefinirCelula(x, y, ' ', c.hud.textoBarra, bg, EstiloNenhum)
	}
}

func bussolaBoss(jx, jy, bx, by int) (rune, int) {
	dx := float64(bx - jx)
	dy := float64(by - jy)
	dist := int(math.Round(math.Sqrt(dx*dx + dy*dy)))
	if dist == 0 {
		return '●', 0
	}
	angulo := math.Atan2(dy, dx) * 180.0 / math.Pi
	switch {
	case angulo >= -22.5 && angulo < 22.5:
		return '→', dist
	case angulo >= 22.5 && angulo < 67.5:
		return '↘', dist
	case angulo >= 67.5 && angulo < 112.5:
		return '↓', dist
	case angulo >= 112.5 && angulo < 157.5:
		return '↙', dist
	case angulo >= 157.5 || angulo < -157.5:
		return '←', dist
	case angulo >= -157.5 && angulo < -112.5:
		return '↖', dist
	case angulo >= -112.5 && angulo < -67.5:
		return '↑', dist
	default:
		return '↗', dist
	}
}
