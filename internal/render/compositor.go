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
	shimmersElemento  [5]GradienteShimmer
	vfx               *SistemaVFX
}

// NovoCompositor inicializa um compositor com BufferCelulas, LUTs de shimmer e SistemaVFX pre-alocados.
func NovoCompositor(largura, altura int) *Compositor {
	var shimmersElem [5]GradienteShimmer
	for _, eid := range jogo.TodosElementos() {
		shimmersElem[int(eid)] = ShimmerElemento(eid)
	}
	return &Compositor{
		buffer:            NovoBufferCelulas(largura, altura),
		paletas:           paletasBiomasPadrao(),
		hud:               paletaHUDPadrao(),
		shimmerUltrathink: ShimmerUltrathink(),
		shimmerPortal:     ShimmerPortal(),
		shimmersElemento:  shimmersElem,
		vfx:               NovoSistemaVFX(false),
	}
}

// ProcessarEventos alimenta o SistemaVFX com o Event Stream do tick atual.
func (c *Compositor) ProcessarEventos(eventos []jogo.Evento) {
	c.vfx.ProcessarEventos(eventos)
}

// AtualizarVFX avanca particulas, dano flutuante, screen shake e hitstop.
func (c *Compositor) AtualizarVFX(dt time.Duration) {
	c.vfx.Atualizar(dt)
}

// HitstopAtivo informa se o congelamento tatil breve de impacto esta ativo.
func (c *Compositor) HitstopAtivo() bool {
	return c.vfx.HitstopAtivo()
}

// DefinirFallbackGeometrico alterna entre particulas Braille e fallback geometrico (· ∙ • ✦).
func (c *Compositor) DefinirFallbackGeometrico(ativo bool) {
	c.vfx.ModoFallbackGeometrico = ativo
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

	// Viewport do mapa (linhas 1 .. altura-2) com iluminacao radial, nevoa de guerra e screen shake seguro.
	alturaViewport := altura - 2
	if alturaViewport > 0 {
		shakeX, shakeY := c.vfx.OffsetShake(tempoSeg)
		camX := jogador.X - largura/2 + shakeX
		camY := jogador.Y - alturaViewport/2 + shakeY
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
					idxElem := int(jogador.Elemento)
					if idxElem < 0 || idxElem >= len(c.shimmersElemento) {
						idxElem = 0
					}
					corJog := c.shimmersElemento[idxElem].Amostrar(vx, telaY, tempoSeg, 1.0)
					c.buffer.DefinirCelula(vx, telaY, glifoJogador(jogador.Classe), corJog, pb.fundoChao, EstiloNegrito)
					continue
				}

				var fatorLuz float64
				if vis == jogo.VisibilidadeVisivel {
					fatorLuz = CalcularFatorLuz(mx-jogador.X, my-jogador.Y, raioEfetivo)
				}

				cel := mapa.CelulaEm(mx, my)
				runa, fgBase, bgBase, estilo := c.resolverCelula(cel, mx, my, vis, motor.PortalAberto(), pb, tempoSeg)

				fg := AplicarIluminacao(fgBase, vis, fatorLuz, pb.ambiente)
				bg := pb.ambiente
				if bgBase != pb.ambiente {
					bg = AplicarIluminacao(bgBase, vis, fatorLuz*0.65, pb.ambiente)
				}
				// Aura elemental sutil nas celulas adjacentes ao jogador.
				if vis == jogo.VisibilidadeVisivel && cel == jogo.CelulaChao {
					distManh := absIntRender(mx-jogador.X) + absIntRender(my-jogador.Y)
					if distManh == 1 {
						bg = misturarLinearRGB(bg, CorElemento(jogador.Elemento), 0.16)
					}
				}
				c.buffer.DefinirCelula(vx, telaY, runa, fg, bg, estilo)
			}
		}

		// Indicador direcional sutil a frente do jogador (sobrescrito por inimigos/telegrafias se presentes).
		c.renderizarIndicadorDirecional(motor, camX, camY, largura, alturaViewport)

		// Renderizar celulas telegrafadas (aviso pulsante de ataque inimigo) e inimigos vivos visiveis.
		c.renderizarTelegrafiasEInimigos(motor, camX, camY, largura, alturaViewport, pb, tempoSeg)

		// Renderizar particulas Braille/geometricas e numeros flutuantes dentro do viewport.
		c.vfx.Renderizar(c.buffer, camX, camY, largura, alturaViewport, pb.ambiente)

		// Barra dedicada de HP do Boss no topo do viewport (linha 1) quando o Boss esta visivel.
		c.renderizarBarraHPBoss(motor, largura, tempoSeg)
	}

	// Rodape discreto (linha altura-1).
	if altura >= 2 {
		c.renderizarHUDInferior(motor, altura-1, tempoSeg)
	}

	return c.buffer.Renderizar()
}

func (c *Compositor) resolverCelula(cel jogo.TipoCelula, mx, my int, vis jogo.EstadoVisibilidade, portalAberto bool, pb *paletaBioma, tempoSeg float64) (rune, RGB, RGB, Estilo) {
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
		return '▣', c.hud.bau, pb.fundoChao, EstiloNegrito
	case jogo.CelulaPortal:
		if !portalAberto {
			return glifoChaoTexturizado(mx, my), pb.chao, pb.fundoChao, EstiloNenhum
		}
		if vis == jogo.VisibilidadeVisivel {
			return '◈', c.shimmerPortal.Amostrar(mx, my, tempoSeg, 1.1), pb.fundoChao, EstiloNegrito
		}
		return '◈', c.shimmerPortal.Amostrar(mx, my, 0, 0), pb.ambiente, EstiloNenhum
	default:
		return glifoChaoTexturizado(mx, my), pb.chao, pb.fundoChao, EstiloNenhum
	}
}

func glifoJogador(classe jogo.ClasseID) rune {
	switch classe {
	case jogo.ClasseMago:
		return '✦'
	case jogo.ClasseLadino:
		return '◆'
	default:
		return '▲'
	}
}

func glifoInimigo(bioma jogo.Bioma, tier jogo.TierInimigo) rune {
	if tier == jogo.TierMiniBoss {
		switch bioma {
		case jogo.BiomaForjaAbissal:
			return 'Ψ'
		case jogo.BiomaPantanoMiasmatico:
			return 'Ω'
		default:
			return 'Ж'
		}
	}
	switch bioma {
	case jogo.BiomaForjaAbissal:
		return 'ψ'
	case jogo.BiomaPantanoMiasmatico:
		return 'ö'
	default:
		return 'ж'
	}
}

func glifoChaoTexturizado(mx, my int) rune {
	h := (mx*31 + my*17) & 15
	switch h {
	case 0:
		return ','
	case 5:
		return '˙'
	default:
		return '·'
	}
}

func absIntRender(v int) int {
	if v < 0 {
		return -v
	}
	return v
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

	// Barra de HP compacta com shimmer elemental 24-bit.
	c.buffer.EscreverTexto(col, 0, "HP ", c.hud.textoDiscreto, c.hud.fundoBarra, EstiloNenhum)
	col += 3

	idxElem := int(jogador.Elemento)
	if idxElem < 0 || idxElem >= len(c.shimmersElemento) {
		idxElem = 0
	}
	shimmerHP := &c.shimmersElemento[idxElem]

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
			corBarra := shimmerHP.Amostrar(col+i, 0, tempoSeg, 0.75)
			c.buffer.DefinirCelula(col+i, 0, '█', corBarra, c.hud.fundoBarra, EstiloNenhum)
		} else {
			c.buffer.DefinirCelula(col+i, 0, '░', c.hud.hpVazio, c.hud.fundoBarra, EstiloNenhum)
		}
	}
	col += larguraBarraHP + 1

	hpTxt := fmt.Sprintf("%d/%d", jogador.HP, jogador.HPMax)
	c.buffer.EscreverTexto(col, 0, hpTxt, c.hud.textoBarra, c.hud.fundoBarra, EstiloNenhum)
	col += len([]rune(hpTxt)) + 2

	// Bussola direcional dinamica: segue o Boss vivo (AC-08.1) ou o Portal aberto.
	var bussolaTxt string
	if motor.PortalAberto() {
		seta, dist := bussolaBoss(jogador.X, jogador.Y, mapa.PortalPonto.X, mapa.PortalPonto.Y)
		bussolaTxt = fmt.Sprintf("Portal: %c %dm", seta, dist)
		c.buffer.EscreverTexto(col, 0, bussolaTxt, c.shimmerPortal.Amostrar(col, 0, tempoSeg, 0.9), c.hud.fundoBarra, EstiloNegrito)
	} else {
		bx, by := mapa.BossPonto.X, mapa.BossPonto.Y
		if boss := encontrarBossVivo(motor); boss != nil {
			bx, by = boss.X, boss.Y
		}
		seta, dist := bussolaBoss(jogador.X, jogador.Y, bx, by)
		bussolaTxt = fmt.Sprintf("Boss: %c %dm", seta, dist)
		c.buffer.EscreverTexto(col, 0, bussolaTxt, c.hud.boss, c.hud.fundoBarra, EstiloNegrito)
	}

	// FPS alinhado a direita.
	fpsTxt := fmt.Sprintf("FPS:%d ", fpsAlvo)
	fpsCol := c.buffer.Largura() - len([]rune(fpsTxt))
	if fpsCol > col+len([]rune(bussolaTxt))+1 {
		c.buffer.EscreverTexto(fpsCol, 0, fpsTxt, c.hud.textoDiscreto, c.hud.fundoBarra, EstiloNenhum)
	}
}

func (c *Compositor) renderizarIndicadorDirecional(motor *jogo.Motor, camX, camY, largura, alturaViewport int) {
	j := motor.Jogador()
	mapa := motor.Mapa()
	dx, dy := 0, 0
	var glifo rune
	switch j.Direcao {
	case jogo.DirecaoNorte:
		dy = -1
		glifo = '˄'
	case jogo.DirecaoSul:
		dy = 1
		glifo = '˅'
	case jogo.DirecaoLeste:
		dx = 1
		glifo = '›'
	case jogo.DirecaoOeste:
		dx = -1
		glifo = '‹'
	default:
		return
	}
	fx, fy := j.X+dx, j.Y+dy
	if mapa.VisibilidadeEm(fx, fy) != jogo.VisibilidadeVisivel {
		return
	}
	cel := mapa.CelulaEm(fx, fy)
	if cel != jogo.CelulaChao && cel != jogo.CelulaPerigo {
		return
	}
	vx := fx - camX
	vy := fy - camY
	if vx < 0 || vx >= largura || vy < 0 || vy >= alturaViewport {
		return
	}
	telaY := vy + 1
	bgAtual := c.buffer.CelulaEm(vx, telaY).BG
	fgSuave := misturarLinearRGB(bgAtual, CorElemento(j.Elemento), 0.72)
	c.buffer.DefinirCelula(vx, telaY, glifo, fgSuave, bgAtual, EstiloNenhum)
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
				c.buffer.DefinirCelula(vx, vy+1, glifoJogador(jogador.Classe), CorElemento(jogador.Elemento), bgTelegrafia, EstiloNegrito)
			} else {
				c.buffer.DefinirCelula(vx, vy+1, '×', fgTelegrafia, bgTelegrafia, EstiloNegrito)
			}
		}
	}

	// 2) Inimigos vivos visiveis (silhuetas 1-coluna distintas por bioma/tier + Boss 3x2).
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

		if in.Tier == jogo.TierBoss {
			c.renderizarBossMultiCelula(motor, vx, vy, largura, alturaViewport, in, pb, tempoSeg)
			continue
		}

		if vx < 0 || vx >= largura || vy < 0 || vy >= alturaViewport {
			continue
		}
		glifo := glifoInimigo(mapa.Bioma, in.Tier)
		estilo := EstiloNenhum
		cor := CorElemento(in.Elemento)
		if in.Tier == jogo.TierMiniBoss {
			estilo = EstiloNegrito
			idxElem := int(in.Elemento)
			if idxElem >= 0 && idxElem < len(c.shimmersElemento) {
				cor = c.shimmersElemento[idxElem].Amostrar(vx, vy+1, tempoSeg, 0.9)
			}
		}
		c.buffer.DefinirCelula(vx, vy+1, glifo, cor, pb.fundoChao, estilo)
	}
}

func (c *Compositor) renderizarBossMultiCelula(motor *jogo.Motor, vx, vy, largura, alturaViewport int, boss *jogo.Inimigo, pb *paletaBioma, tempoSeg float64) {
	mapa := motor.Mapa()
	jogador := motor.Jogador()
	corCorpo := c.hud.boss
	corOlho := RGB{R: 255, G: 236, B: 112}
	idxElem := int(boss.Elemento)
	if idxElem < 0 || idxElem >= len(c.shimmersElemento) {
		idxElem = 0
	}
	shimmerBoss := &c.shimmersElemento[idxElem]

	// Sprite 3x2 imponente ancorado em (vx, vy):
	// Linha superior (vy-1): ▄ █ ▄
	// Linha central  (vy):   ◉ ▓ ◉
	type celSprite struct {
		dx, dy int
		r      rune
		olho   bool
	}
	partes := [6]celSprite{
		{-1, -1, '▄', false},
		{0, -1, '█', false},
		{1, -1, '▄', false},
		{-1, 0, '◉', true},
		{0, 0, '▓', false},
		{1, 0, '◉', true},
	}

	for _, pt := range partes {
		mx := boss.X + pt.dx
		my := boss.Y + pt.dy
		// Nunca sobrescrever o jogador em combate corpo a corpo nem paredes solidas nas celulas perifericas.
		if mx == jogador.X && my == jogador.Y {
			continue
		}
		if (pt.dx != 0 || pt.dy != 0) && mapa.CelulaEm(mx, my) == jogo.CelulaParede {
			continue
		}
		sx := vx + pt.dx
		sy := vy + pt.dy
		if sx < 0 || sx >= largura || sy < 0 || sy >= alturaViewport {
			continue
		}
		fg := shimmerBoss.Amostrar(sx, sy+1, tempoSeg, 1.0)
		if pt.dx == 0 && pt.dy == -1 {
			fg = corCorpo
		}
		if pt.olho {
			fg = corOlho
		}
		c.buffer.DefinirCelula(sx, sy+1, pt.r, fg, pb.fundoChao, EstiloNegrito)
	}
}

func (c *Compositor) renderizarBarraHPBoss(motor *jogo.Motor, largura int, tempoSeg float64) {
	boss := encontrarBossVivo(motor)
	if boss == nil {
		return
	}
	if motor.Mapa().VisibilidadeEm(boss.X, boss.Y) != jogo.VisibilidadeVisivel {
		return
	}
	const larguraBarra = 14
	cheios := 0
	if boss.HPMax > 0 && boss.HP > 0 {
		cheios = (boss.HP * larguraBarra) / boss.HPMax
		if cheios > larguraBarra {
			cheios = larguraBarra
		}
	}
	prefixo := fmt.Sprintf(" ❖ %s ", boss.Nome)
	sufixo := fmt.Sprintf(" %d/%d ", boss.HP, boss.HPMax)
	totalLen := len([]rune(prefixo)) + larguraBarra + len([]rune(sufixo))
	inicioX := (largura - totalLen) / 2
	if inicioX < 0 {
		inicioX = 0
	}

	col := inicioX
	c.buffer.EscreverTexto(col, 1, prefixo, c.hud.boss, c.hud.fundoBarra, EstiloNegrito)
	col += len([]rune(prefixo))
	for i := 0; i < larguraBarra; i++ {
		if i < cheios {
			cor := c.shimmerUltrathink.Amostrar(col+i, 1, tempoSeg, 0.9)
			c.buffer.DefinirCelula(col+i, 1, '█', cor, c.hud.fundoBarra, EstiloNenhum)
		} else {
			c.buffer.DefinirCelula(col+i, 1, '░', c.hud.hpVazio, c.hud.fundoBarra, EstiloNenhum)
		}
	}
	col += larguraBarra
	c.buffer.EscreverTexto(col, 1, sufixo, c.hud.textoBarra, c.hud.fundoBarra, EstiloNegrito)
}

func encontrarBossVivo(motor *jogo.Motor) *jogo.Inimigo {
	inimigos := motor.Inimigos()
	for i := range inimigos {
		if inimigos[i].Vivo && inimigos[i].Tier == jogo.TierBoss {
			return &inimigos[i]
		}
	}
	return nil
}

func (c *Compositor) renderizarHUDInferior(motor *jogo.Motor, y int, tempoSeg float64) {
	c.preencherLinha(y, c.hud.fundoBarra)
	j := motor.Jogador()
	col := 1

	// Indicadores geometricos de cooldown (◆ pronto / ◇ recarregando).
	corElem := CorElemento(j.Elemento)
	for slot := 0; slot < 3; slot++ {
		cd := j.CooldownHabilidades[slot]
		if cd <= 0 {
			tag := fmt.Sprintf("◆%d ", slot+1)
			c.buffer.EscreverTexto(col, y, tag, corElem, c.hud.fundoBarra, EstiloNegrito)
			col += len([]rune(tag))
		} else {
			tag := fmt.Sprintf("◇%d:%.0fs ", slot+1, math.Ceil(cd.Seconds()))
			c.buffer.EscreverTexto(col, y, tag, c.hud.textoDiscreto, c.hud.fundoBarra, EstiloNenhum)
			col += len([]rune(tag))
		}
	}

	pocaoTxt := fmt.Sprintf("| [H]x%d ", j.Pocoes)
	c.buffer.EscreverTexto(col, y, pocaoTxt, c.hud.hpCheio, c.hud.fundoBarra, EstiloNegrito)
	col += len([]rune(pocaoTxt))

	// Nivel + barra de XP compacta com shimmer elemental (fecha TD-009) + Ouro.
	nvTxt := fmt.Sprintf("| Nv.%d ", j.Nivel)
	c.buffer.EscreverTexto(col, y, nvTxt, c.hud.textoBarra, c.hud.fundoBarra, EstiloNenhum)
	col += len([]rune(nvTxt))

	idxElem := int(j.Elemento)
	if idxElem < 0 || idxElem >= len(c.shimmersElemento) {
		idxElem = 0
	}
	shimmerXP := &c.shimmersElemento[idxElem]
	const larguraBarraXP = 6
	xpCheios := 0
	if j.XPProximoNivel > 0 && j.XP > 0 {
		xpCheios = (j.XP * larguraBarraXP) / j.XPProximoNivel
		if xpCheios > larguraBarraXP {
			xpCheios = larguraBarraXP
		}
	}
	for i := 0; i < larguraBarraXP; i++ {
		if i < xpCheios {
			c.buffer.DefinirCelula(col+i, y, '█', shimmerXP.Amostrar(col+i, y, tempoSeg, 0.75), c.hud.fundoBarra, EstiloNenhum)
		} else {
			c.buffer.DefinirCelula(col+i, y, '░', c.hud.hpVazio, c.hud.fundoBarra, EstiloNenhum)
		}
	}
	col += larguraBarraXP + 1

	ouroTxt := fmt.Sprintf("$%d ", j.Ouro)
	c.buffer.EscreverTexto(col, y, ouroTxt, c.hud.bau, c.hud.fundoBarra, EstiloNegrito)
	col += len([]rune(ouroTxt))

	// Badges de status ativos (Escudo / Regeneracao).
	if j.Escudo > 0 {
		escTxt := fmt.Sprintf("[ESC:%d] ", j.Escudo)
		c.buffer.EscreverTexto(col, y, escTxt, c.hud.bau, c.hud.fundoBarra, EstiloNegrito)
		col += len([]rune(escTxt))
	}
	if j.TempoRegenAgua > 0 {
		regTxt := "[REG] "
		c.buffer.EscreverTexto(col, y, regTxt, c.hud.hpCheio, c.hud.fundoBarra, EstiloNegrito)
		col += len([]rune(regTxt))
	}
	if j.TempoPerigoResidual > 0 {
		ardTxt := "[ARD] "
		c.buffer.EscreverTexto(col, y, ardTxt, c.hud.boss, c.hud.fundoBarra, EstiloNegrito)
		col += len([]rune(ardTxt))
	}

	infoTxt := "| [Espaço]Atq [Q]Sair "
	c.buffer.EscreverTexto(col, y, infoTxt, c.hud.textoDiscreto, c.hud.fundoBarra, EstiloNenhum)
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
