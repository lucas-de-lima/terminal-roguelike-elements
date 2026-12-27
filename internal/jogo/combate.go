package jogo

import (
	"math"
	"time"
)

const (
	IntervaloDanoPerigo      = 500 * time.Millisecond
	CooldownEntradaPerigo    = 450 * time.Millisecond
	DuracaoPerigoResidual    = 1500 * time.Millisecond
	IntervaloPerigoResidual  = 500 * time.Millisecond
	DanoBasePerigo           = 7
	DanoResidualPerigo       = 4
	PocoesIniciais           = 3
)

// EhAcaoMovimento informa se o tipo de acao representa deslocamento sujeito a CooldownPasso.
func EhAcaoMovimento(tipo TipoAcao) bool {
	switch tipo {
	case AcaoMoverNorte, AcaoMoverSul, AcaoMoverLeste, AcaoMoverOeste:
		return true
	default:
		return false
	}
}

func vetorDirecao(d Direcao) (float64, float64) {
	switch d {
	case DirecaoNorte:
		return 0, -1
	case DirecaoSul:
		return 0, 1
	case DirecaoLeste:
		return 1, 0
	case DirecaoOeste:
		return -1, 0
	default:
		return 0, 1
	}
}

func (m *Motor) atualizarTimersJogador(dt time.Duration) {
	if m.jogador.CooldownAtaqueBasico > 0 {
		m.jogador.CooldownAtaqueBasico -= dt
		if m.jogador.CooldownAtaqueBasico < 0 {
			m.jogador.CooldownAtaqueBasico = 0
		}
	}
	for i := range m.jogador.CooldownHabilidades {
		if m.jogador.CooldownHabilidades[i] > 0 {
			m.jogador.CooldownHabilidades[i] -= dt
			if m.jogador.CooldownHabilidades[i] < 0 {
				m.jogador.CooldownHabilidades[i] = 0
			}
		}
	}

	// Escudo temporario (Terra).
	if m.jogador.TempoEscudo > 0 {
		m.jogador.TempoEscudo -= dt
		if m.jogador.TempoEscudo <= 0 {
			m.jogador.TempoEscudo = 0
			m.jogador.Escudo = 0
		}
	}

	// Regeneracao temporaria (Agua).
	if m.jogador.TempoRegenAgua > 0 {
		m.jogador.TempoRegenAgua -= dt
		m.jogador.TickRegenAgua -= dt
		if m.jogador.TickRegenAgua <= 0 {
			m.jogador.TickRegenAgua = 750 * time.Millisecond
			cura := maxInt(4, m.jogador.HPMax/20)
			m.curarJogador(cura)
		}
		if m.jogador.TempoRegenAgua <= 0 {
			m.jogador.TempoRegenAgua = 0
		}
	}

	if m.jogador.CooldownPerigoEntrada > 0 {
		m.jogador.CooldownPerigoEntrada -= dt
		if m.jogador.CooldownPerigoEntrada < 0 {
			m.jogador.CooldownPerigoEntrada = 0
		}
	}

	// Dano periodico punitivo ao permanecer em zona de perigo (lava/miasma/gelo).
	if m.mapa.CelulaEm(m.jogador.X, m.jogador.Y) == CelulaPerigo {
		m.jogador.TimerPerigo += dt
		if m.jogador.TimerPerigo >= IntervaloDanoPerigo {
			m.jogador.TimerPerigo -= IntervaloDanoPerigo
			m.aplicarDanoNoJogador(DanoBasePerigo, m.elementoDoBioma(), 1.0, EventoDanoPerigo)
			m.jogador.TempoPerigoResidual = DuracaoPerigoResidual
			if m.jogador.TickPerigoResidual <= 0 {
				m.jogador.TickPerigoResidual = IntervaloPerigoResidual
			}
		}
	} else {
		m.jogador.TimerPerigo = 0
		// DoT residual breve mesmo apos sair da celula de perigo (AC-08.5).
		if m.jogador.TempoPerigoResidual > 0 {
			m.jogador.TempoPerigoResidual -= dt
			m.jogador.TickPerigoResidual -= dt
			if m.jogador.TickPerigoResidual <= 0 {
				m.jogador.TickPerigoResidual = IntervaloPerigoResidual
				m.aplicarDanoNoJogador(DanoResidualPerigo, m.elementoDoBioma(), 1.0, EventoDanoPerigo)
			}
			if m.jogador.TempoPerigoResidual <= 0 {
				m.jogador.TempoPerigoResidual = 0
				m.jogador.TickPerigoResidual = 0
			}
		}
	}
}

func (m *Motor) aplicarPerigoAoEntrar() {
	if m.mapa.CelulaEm(m.jogador.X, m.jogador.Y) != CelulaPerigo {
		return
	}
	m.jogador.TempoPerigoResidual = DuracaoPerigoResidual
	m.jogador.TickPerigoResidual = IntervaloPerigoResidual
	if m.jogador.CooldownPerigoEntrada <= 0 {
		m.jogador.CooldownPerigoEntrada = CooldownEntradaPerigo
		m.jogador.TimerPerigo = 0
		m.aplicarDanoNoJogador(DanoBasePerigo, m.elementoDoBioma(), 1.0, EventoDanoPerigo)
	}
}

func (m *Motor) elementoDoBioma() ElementoID {
	switch m.mapa.Bioma {
	case BiomaForjaAbissal:
		return ElementoFogo
	case BiomaPantanoMiasmatico:
		return ElementoTerra
	default:
		return ElementoAgua
	}
}

func (m *Motor) executarAcaoCombate(tipo TipoAcao) {
	switch tipo {
	case AcaoAtaqueBasico:
		if m.jogador.CooldownAtaqueBasico > 0 {
			return
		}
		hab := m.jogador.AtaqueBasico
		m.jogador.CooldownAtaqueBasico = hab.Cooldown
		m.dispararHabilidade(hab)

	case AcaoHabilidade1:
		m.usarHabilidadeSlot(0)
	case AcaoHabilidade2:
		m.usarHabilidadeSlot(1)
	case AcaoHabilidade3:
		m.usarHabilidadeSlot(2)

	case AcaoUsarPocao:
		m.usarPocao()
	}
}

func (m *Motor) usarHabilidadeSlot(slot int) {
	if slot < 0 || slot >= len(m.jogador.Habilidades) {
		return
	}
	if m.jogador.CooldownHabilidades[slot] > 0 {
		return
	}
	hab := m.jogador.Habilidades[slot]
	m.jogador.CooldownHabilidades[slot] = hab.Cooldown
	m.dispararHabilidade(hab)
}

func (m *Motor) usarPocao() {
	if m.jogador.Pocoes <= 0 || m.jogador.HP >= m.jogador.HPMax {
		return
	}
	m.jogador.Pocoes--
	cura := maxInt(35, (m.jogador.HPMax*40)/100)
	m.curarJogador(cura)
}

func (m *Motor) curarJogador(quantidade int) {
	if quantidade <= 0 || m.jogador.HP >= m.jogador.HPMax {
		return
	}
	antes := m.jogador.HP
	m.jogador.HP += quantidade
	if m.jogador.HP > m.jogador.HPMax {
		m.jogador.HP = m.jogador.HPMax
	}
	curado := m.jogador.HP - antes
	if curado > 0 {
		m.eventosTick = append(m.eventosTick, Evento{
			Tipo:     EventoCura,
			X:        m.jogador.X,
			Y:        m.jogador.Y,
			Valor:    curado,
			Elemento: m.jogador.Elemento,
		})
	}
}

func (m *Motor) aplicarDanoNoJogador(dano int, elem ElementoID, mult float64, tipoEv TipoEvento) {
	if dano <= 0 {
		return
	}
	restante := dano
	if m.jogador.Escudo > 0 {
		if m.jogador.Escudo >= restante {
			m.jogador.Escudo -= restante
			restante = 0
		} else {
			restante -= m.jogador.Escudo
			m.jogador.Escudo = 0
		}
	}
	m.jogador.HP -= restante
	if m.jogador.HP < 0 {
		m.jogador.HP = 0
	}
	m.eventosTick = append(m.eventosTick, Evento{
		Tipo:              tipoEv,
		X:                 m.jogador.X,
		Y:                 m.jogador.Y,
		Valor:             restante,
		MultiplicadorElem: mult,
		Elemento:          elem,
	})
	if m.jogador.HP <= 0 && m.estado == EstadoExploracao {
		m.estado = EstadoGameOver
		m.eventosTick = append(m.eventosTick, Evento{
			Tipo:     EventoGameOver,
			X:        m.jogador.X,
			Y:        m.jogador.Y,
			Elemento: m.jogador.Elemento,
		})
	}
}

func (m *Motor) dispararHabilidade(hab Habilidade) {
	dirX, dirY := vetorDirecao(m.jogador.Direcao)
	alvoPrincipal := m.buscarAlvoNoCone(hab.Alcance, dirX, dirY)

	alvoX := m.jogador.X + int(dirX)*hab.Alcance
	alvoY := m.jogador.Y + int(dirY)*hab.Alcance
	if alvoPrincipal != nil {
		alvoX = alvoPrincipal.X
		alvoY = alvoPrincipal.Y
	}

	m.eventosTick = append(m.eventosTick, Evento{
		Tipo:     EventoAtaqueExecutado,
		OrigemX:  m.jogador.X,
		OrigemY:  m.jogador.Y,
		X:        alvoX,
		Y:        alvoY,
		Elemento: m.jogador.Elemento,
		Forma:    hab.Forma,
	})

	alvos := make([]*Inimigo, 0, 4)

	switch hab.Forma {
	case FormaNova:
		for i := range m.inimigos {
			in := &m.inimigos[i]
			if !in.Vivo {
				continue
			}
			if distEuclidiana(m.jogador.X, m.jogador.Y, in.X, in.Y) <= float64(hab.Alcance)+0.4 {
				alvos = append(alvos, in)
			}
		}

	case FormaArea:
		centroX, centroY := alvoX, alvoY
		for i := range m.inimigos {
			in := &m.inimigos[i]
			if !in.Vivo {
				continue
			}
			if distEuclidiana(centroX, centroY, in.X, in.Y) <= 2.2 {
				alvos = append(alvos, in)
			}
		}

	case FormaInvestida:
		// Avanca ate alcance-1 celulas livres em direcao ao alvo/direcao e golpeia na chegada.
		passosMax := maxInt(1, hab.Alcance-1)
		stepX := int(dirX)
		stepY := int(dirY)
		if alvoPrincipal != nil {
			stepX = sinalInt(alvoPrincipal.X - m.jogador.X)
			stepY = sinalInt(alvoPrincipal.Y - m.jogador.Y)
		}
		for s := 0; s < passosMax; s++ {
			nx, ny := m.jogador.X+stepX, m.jogador.Y+stepY
			if !m.mapa.Caminhavel(nx, ny) || m.temInimigoVivoEm(nx, ny) {
				break
			}
			m.jogador.X = nx
			m.jogador.Y = ny
		}
		m.mapa.AtualizarVisibilidade(m.jogador.X, m.jogador.Y, m.raioVisao)
		m.coletarBauSePresente()
		m.coletarCristalSePresente()
		m.aplicarPerigoAoEntrar()
		m.verificarEntradaPortal()
		if m.estado != EstadoExploracao {
			return
		}
		if alvoPrincipal != nil && alvoPrincipal.Vivo && distEuclidiana(m.jogador.X, m.jogador.Y, alvoPrincipal.X, alvoPrincipal.Y) <= 2.2 {
			alvos = append(alvos, alvoPrincipal)
		} else {
			for i := range m.inimigos {
				in := &m.inimigos[i]
				if in.Vivo && distEuclidiana(m.jogador.X, m.jogador.Y, in.X, in.Y) <= 1.6 {
					alvos = append(alvos, in)
				}
			}
		}

	case FormaProjetil:
		if alvoPrincipal != nil {
			alvos = append(alvos, alvoPrincipal)
		}

	default: // FormaCone
		for i := range m.inimigos {
			in := &m.inimigos[i]
			if !in.Vivo {
				continue
			}
			if m.estaNoCone(in.X, in.Y, hab.Alcance, dirX, dirY) {
				alvos = append(alvos, in)
			}
		}
		if len(alvos) == 0 && alvoPrincipal != nil {
			alvos = append(alvos, alvoPrincipal)
		}
	}

	for _, alvo := range alvos {
		if !alvo.Vivo {
			continue
		}
		m.resolverGolpeEmInimigo(alvo, hab)
	}
}

func (m *Motor) buscarAlvoNoCone(alcance int, dirX, dirY float64) *Inimigo {
	var melhor *Inimigo
	melhorDist := math.MaxFloat64

	for i := range m.inimigos {
		in := &m.inimigos[i]
		if !in.Vivo {
			continue
		}
		if !m.estaNoCone(in.X, in.Y, alcance, dirX, dirY) {
			continue
		}
		d := distEuclidiana(m.jogador.X, m.jogador.Y, in.X, in.Y)
		if d < melhorDist {
			melhorDist = d
			melhor = in
		}
	}
	return melhor
}

func (m *Motor) estaNoCone(tx, ty, alcance int, dirX, dirY float64) bool {
	dx := float64(tx - m.jogador.X)
	dy := float64(ty - m.jogador.Y)
	dist := math.Sqrt(dx*dx + dy*dy)
	if dist == 0 || dist > float64(alcance)+0.45 {
		return false
	}
	// Auto-mira suave em cone frontal (~138 graus: cos >= 0.35) ou adjacencia imediata.
	dot := (dx/dist)*dirX + (dy/dist)*dirY
	if dot < 0.35 && dist > 1.1 {
		return false
	}
	return m.mapa.temLinhaDeVisao(m.jogador.X, m.jogador.Y, tx, ty)
}

func (m *Motor) resolverGolpeEmInimigo(alvo *Inimigo, hab Habilidade) {
	base := float64(m.jogador.Ataque)*hab.MultiplicadorDano - float64(alvo.Defesa)/2.0
	if base < 1 {
		base = 1
	}
	multElem := MultiplicadorElemental(m.jogador.Elemento, alvo.Elemento)
	crit := m.rng.Float64() < m.jogador.Critico
	multCrit := 1.0
	if crit {
		multCrit = 1.5
	}

	danoFinal := maxInt(1, int(math.Round(base*multElem*multCrit)))
	m.aplicarDanoEmInimigo(alvo, danoFinal, crit, multElem, m.jogador.Elemento)

	if hab.AplicaEfeito {
		m.aplicarEfeitoElemental(alvo, danoFinal)
	}
}

func (m *Motor) aplicarDanoEmInimigo(alvo *Inimigo, dano int, crit bool, multElem float64, elem ElementoID) {
	if !alvo.Vivo || dano <= 0 {
		return
	}
	alvo.HP -= dano
	m.eventosTick = append(m.eventosTick, Evento{
		Tipo:              EventoDanoCausado,
		X:                 alvo.X,
		Y:                 alvo.Y,
		Valor:             dano,
		Critico:           crit,
		MultiplicadorElem: multElem,
		Elemento:          elem,
		AlvoID:            alvo.ID,
	})

	if alvo.HP <= 0 {
		alvo.HP = 0
		alvo.Vivo = false
		alvo.CelulasTelegrafadas = alvo.CelulasTelegrafadas[:0]
		m.eventosTick = append(m.eventosTick, Evento{
			Tipo:     EventoInimigoAbatido,
			X:        alvo.X,
			Y:        alvo.Y,
			Elemento: alvo.Elemento,
			AlvoID:   alvo.ID,
		})
		m.processarAbateInimigo(alvo)
	}
}

func (m *Motor) aplicarEfeitoElemental(alvo *Inimigo, danoBase int) {
	defElem := ObterElemento(m.jogador.Elemento)
	m.eventosTick = append(m.eventosTick, Evento{
		Tipo:     EventoEfeitoElemental,
		X:        alvo.X,
		Y:        alvo.Y,
		Elemento: m.jogador.Elemento,
		Efeito:   defElem.Efeito,
		AlvoID:   alvo.ID,
	})

	switch defElem.Efeito {
	case EfeitoQueimadura:
		if alvo.Vivo {
			alvo.TempoQueimadura = 3 * time.Second
			alvo.TickQueimadura = 500 * time.Millisecond
			alvo.DanoQueimadura = maxInt(3, m.jogador.Ataque/3)
		}

	case EfeitoRecuoRajada:
		if alvo.Vivo {
			rx := sinalInt(alvo.X - m.jogador.X)
			ry := sinalInt(alvo.Y - m.jogador.Y)
			if rx == 0 && ry == 0 {
				dx, dy := vetorDirecao(m.jogador.Direcao)
				rx, ry = int(dx), int(dy)
			}
			for passo := 0; passo < 2; passo++ {
				if !m.moverInimigoSeLivre(alvo, alvo.X+rx, alvo.Y+ry) {
					break
				}
			}
		}

	case EfeitoChoqueCadeia:
		danoCadeia := maxInt(1, (danoBase*60)/100)
		saltos := 0
		for i := range m.inimigos {
			outro := &m.inimigos[i]
			if !outro.Vivo || outro.ID == alvo.ID {
				continue
			}
			if distEuclidiana(alvo.X, alvo.Y, outro.X, outro.Y) <= 4.2 {
				mult := MultiplicadorElemental(ElementoRaio, outro.Elemento)
				dano := maxInt(1, int(math.Round(float64(danoCadeia)*mult)))
				m.aplicarDanoEmInimigo(outro, dano, false, mult, ElementoRaio)
				saltos++
				if saltos >= 2 {
					break
				}
			}
		}

	case EfeitoEscudoImpacto:
		escudo := maxInt(12, m.jogador.HPMax/6)
		m.jogador.Escudo += escudo
		tetoEscudo := maxInt(20, m.jogador.HPMax/2)
		if m.jogador.Escudo > tetoEscudo {
			m.jogador.Escudo = tetoEscudo
		}
		m.jogador.TempoEscudo = 4 * time.Second
		if alvo.Vivo {
			alvo.TempoAtordoado = 1200 * time.Millisecond
		}

	case EfeitoLentidaoFluxo:
		if alvo.Vivo {
			alvo.TempoLentidao = 3 * time.Second
		}
		m.jogador.TempoRegenAgua = 3 * time.Second
		if m.jogador.TickRegenAgua <= 0 {
			m.jogador.TickRegenAgua = 750 * time.Millisecond
		}
	}
}

func (m *Motor) temInimigoVivoEm(x, y int) bool {
	for i := range m.inimigos {
		if m.inimigos[i].Vivo && m.inimigos[i].X == x && m.inimigos[i].Y == y {
			return true
		}
	}
	return false
}

func distEuclidiana(x1, y1, x2, y2 int) float64 {
	dx := float64(x2 - x1)
	dy := float64(y2 - y1)
	return math.Sqrt(dx*dx + dy*dy)
}
