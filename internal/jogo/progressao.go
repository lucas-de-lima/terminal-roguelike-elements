package jogo

import "time"

const (
	XPInicialProximoNivel = 50
	IncrementoXPNivel     = 35
	XPCristal             = 15
)

// OpcaoMelhoria representa uma escolha de melhoria em EstadoLevelUp ou EstadoMarco.
type OpcaoMelhoria struct {
	Titulo            string
	Descricao         string
	BonusHP           int
	BonusAtaque       int
	BonusDefesa       int
	BonusCritico      float64
	ReducaoCooldownMs int
}

// TipoItemLoja classifica os itens vendidos na Loja do Mercador do Abismo.
type TipoItemLoja uint8

const (
	ItemLojaPocao TipoItemLoja = iota
	ItemLojaForjaArma
	ItemLojaArmadura
	ItemLojaAmuletoCrit
)

// ItemLoja descreve uma oferta imutavel na Loja entre andares.
type ItemLoja struct {
	Nome      string
	Descricao string
	Preco     int
	Tipo      TipoItemLoja
}

// OpcoesLevelUpPadrao retorna as 3 opcoes de melhoria por nivel.
func OpcoesLevelUpPadrao() [3]OpcaoMelhoria {
	return [3]OpcaoMelhoria{
		{
			Titulo:      "Lâmina Afiada",
			Descricao:   "+4 Ataque e +2% Crítico",
			BonusAtaque: 4,
			BonusCritico: 0.02,
		},
		{
			Titulo:      "Vigor do Abismo",
			Descricao:   "+20 HP Máximo (cura +20) e +2 Defesa",
			BonusHP:     20,
			BonusDefesa: 2,
		},
		{
			Titulo:            "Fluxo Acelerado",
			Descricao:         "-150ms Cooldown nas habilidades e +2 Ataque",
			BonusAtaque:       2,
			ReducaoCooldownMs: 150,
		},
	}
}

// OpcoesMarcoPadrao retorna as 3 recompensas permanentes de Marco (a cada 5 niveis).
func OpcoesMarcoPadrao() [3]OpcaoMelhoria {
	return [3]OpcaoMelhoria{
		{
			Titulo:       "Marco do Conquistador",
			Descricao:    "+8 Ataque e +5% Crítico permanentes",
			BonusAtaque:  8,
			BonusCritico: 0.05,
		},
		{
			Titulo:      "Marco do Colosso",
			Descricao:   "+45 HP Máximo (cura total) e +5 Defesa",
			BonusHP:     45,
			BonusDefesa: 5,
		},
		{
			Titulo:            "Marco da Maestria",
			Descricao:         "-300ms Cooldown, +4 Ataque e +4% Crítico",
			BonusAtaque:       4,
			BonusCritico:      0.04,
			ReducaoCooldownMs: 300,
		},
	}
}

// ItensLojaPadrao retorna o catalogo imutavel da Loja do Mercador do Abismo.
func ItensLojaPadrao() [4]ItemLoja {
	return [4]ItemLoja{
		{
			Nome:      "Poção Vital",
			Descricao: "+1 Poção de cura ([H])",
			Preco:     25,
			Tipo:      ItemLojaPocao,
		},
		{
			Nome:      "Forja Elemental",
			Descricao: "+5 Ataque permanente",
			Preco:     45,
			Tipo:      ItemLojaForjaArma,
		},
		{
			Nome:      "Placa Abissal",
			Descricao: "+20 HP Máximo e +3 Defesa",
			Preco:     40,
			Tipo:      ItemLojaArmadura,
		},
		{
			Nome:      "Amuleto de Foco",
			Descricao: "+5% Crítico permanente",
			Preco:     50,
			Tipo:      ItemLojaAmuletoCrit,
		},
	}
}

func (m *Motor) coletarBauSePresente() {
	if m.mapa.CelulaEm(m.jogador.X, m.jogador.Y) != CelulaBau {
		return
	}
	m.mapa.definirCelulaSegura(m.jogador.X, m.jogador.Y, CelulaChao)

	ouroGanho := 25 + m.rng.IntN(16)
	m.jogador.Ouro += ouroGanho
	m.jogador.Pocoes++
	m.jogador.XP += 20

	m.eventosTick = append(m.eventosTick, Evento{
		Tipo:     EventoBauAberto,
		X:        m.jogador.X,
		Y:        m.jogador.Y,
		Valor:    ouroGanho,
		Elemento: m.jogador.Elemento,
	})

	m.verificarLevelUp()
}

func (m *Motor) coletarCristalSePresente() {
	if m.mapa.CelulaEm(m.jogador.X, m.jogador.Y) != CelulaCristal {
		return
	}
	m.mapa.definirCelulaSegura(m.jogador.X, m.jogador.Y, CelulaChao)

	ouroGanho := 8 + m.rng.IntN(7)
	m.jogador.Ouro += ouroGanho
	m.jogador.XP += XPCristal

	m.eventosTick = append(m.eventosTick, Evento{
		Tipo:     EventoCristalColetado,
		X:        m.jogador.X,
		Y:        m.jogador.Y,
		Valor:    ouroGanho,
		Elemento: m.jogador.Elemento,
	})

	m.verificarLevelUp()
}

func (m *Motor) verificarEntradaPortal() {
	if !m.portalAberto || m.estado != EstadoExploracao {
		return
	}
	if m.jogador.X == m.mapa.PortalPonto.X && m.jogador.Y == m.mapa.PortalPonto.Y {
		if m.andarAtual < TotalAndares {
			m.estado = EstadoLoja
			m.itensLoja = ItensLojaPadrao()
			m.mensagemLoja = ""
		}
	}
}

func (m *Motor) processarAbateInimigo(alvo *Inimigo) {
	m.jogador.Abates++

	xpGanho := 25
	ouroGanho := 15
	switch alvo.Tier {
	case TierMiniBoss:
		xpGanho = 60
		ouroGanho = 40
	case TierBoss:
		xpGanho = 120
		ouroGanho = 80
	}

	m.jogador.XP += xpGanho
	m.jogador.Ouro += ouroGanho

	if alvo.Tier == TierBoss {
		if m.andarAtual >= TotalAndares {
			m.estado = EstadoVitoria
			m.eventosTick = append(m.eventosTick, Evento{
				Tipo:     EventoVitoria,
				X:        alvo.X,
				Y:        alvo.Y,
				Elemento: m.jogador.Elemento,
			})
			return
		}
		m.portalAberto = true
		m.mapa.definirCelulaSegura(m.mapa.PortalPonto.X, m.mapa.PortalPonto.Y, CelulaPortal)
		m.eventosTick = append(m.eventosTick, Evento{
			Tipo:     EventoPortalAberto,
			X:        m.mapa.PortalPonto.X,
			Y:        m.mapa.PortalPonto.Y,
			Elemento: m.jogador.Elemento,
		})
	}

	m.verificarLevelUp()
}

func (m *Motor) verificarLevelUp() {
	if m.estado != EstadoExploracao {
		return
	}
	if m.jogador.XP < m.jogador.XPProximoNivel {
		return
	}

	m.jogador.XP -= m.jogador.XPProximoNivel
	m.jogador.Nivel++
	m.jogador.XPProximoNivel = XPInicialProximoNivel + (m.jogador.Nivel-1)*IncrementoXPNivel

	// Cura leve ao subir de nivel.
	cura := maxInt(10, (m.jogador.HPMax*15)/100)
	m.jogador.HP += cura
	if m.jogador.HP > m.jogador.HPMax {
		m.jogador.HP = m.jogador.HPMax
	}

	m.eventosTick = append(m.eventosTick, Evento{
		Tipo:     EventoSubiuNivel,
		X:        m.jogador.X,
		Y:        m.jogador.Y,
		Valor:    m.jogador.Nivel,
		Elemento: m.jogador.Elemento,
	})

	if m.jogador.Nivel%5 == 0 {
		m.opcoesMelhoria = OpcoesMarcoPadrao()
		m.estado = EstadoMarco
	} else {
		m.opcoesMelhoria = OpcoesLevelUpPadrao()
		m.estado = EstadoLevelUp
	}
}

// AplicarMelhoria aplica a escolha (0..2) em EstadoLevelUp ou EstadoMarco e retoma exploracao.
func (m *Motor) AplicarMelhoria(idx int) bool {
	if m.estado != EstadoLevelUp && m.estado != EstadoMarco {
		return false
	}
	if idx < 0 || idx >= len(m.opcoesMelhoria) {
		return false
	}
	op := m.opcoesMelhoria[idx]
	m.jogador.HPMax += op.BonusHP
	if m.estado == EstadoMarco && op.BonusHP > 0 {
		m.jogador.HP = m.jogador.HPMax
	} else {
		m.jogador.HP += op.BonusHP
		if m.jogador.HP > m.jogador.HPMax {
			m.jogador.HP = m.jogador.HPMax
		}
	}
	m.jogador.Ataque += op.BonusAtaque
	m.jogador.Defesa += op.BonusDefesa
	m.jogador.Critico += op.BonusCritico
	if m.jogador.Critico > 0.80 {
		m.jogador.Critico = 0.80
	}
	if op.ReducaoCooldownMs > 0 {
		red := time.Duration(op.ReducaoCooldownMs) * time.Millisecond
		for i := range m.jogador.Habilidades {
			novo := m.jogador.Habilidades[i].Cooldown - red
			if novo < 800*time.Millisecond {
				novo = 800 * time.Millisecond
			}
			m.jogador.Habilidades[i].Cooldown = novo
		}
	}

	m.estado = EstadoExploracao
	// Caso o jogador ainda tenha XP residual para outro nivel, abre novo Level Up.
	m.verificarLevelUp()
	return true
}

// ComprarItemLoja processa uma compra na Loja do Mercador do Abismo.
func (m *Motor) ComprarItemLoja(idx int) bool {
	if m.estado != EstadoLoja {
		return false
	}
	if idx < 0 || idx >= len(m.itensLoja) {
		return false
	}
	item := m.itensLoja[idx]
	if m.jogador.Ouro < item.Preco {
		m.mensagemLoja = "Ouro insuficiente para " + item.Nome
		return false
	}

	m.jogador.Ouro -= item.Preco
	switch item.Tipo {
	case ItemLojaPocao:
		m.jogador.Pocoes++
	case ItemLojaForjaArma:
		m.jogador.Ataque += 5
	case ItemLojaArmadura:
		m.jogador.HPMax += 20
		m.jogador.HP += 20
		if m.jogador.HP > m.jogador.HPMax {
			m.jogador.HP = m.jogador.HPMax
		}
		m.jogador.Defesa += 3
	case ItemLojaAmuletoCrit:
		m.jogador.Critico += 0.05
		if m.jogador.Critico > 0.80 {
			m.jogador.Critico = 0.80
		}
	}
	m.mensagemLoja = "Comprado: " + item.Nome
	return true
}

// SairDaLojaEDescer fecha a Loja e avanca para o proximo andar com bioma distinto.
func (m *Motor) SairDaLojaEDescer() bool {
	if m.estado != EstadoLoja {
		return false
	}
	if !m.AvancarAndar() {
		return false
	}
	m.portalAberto = false
	m.mensagemLoja = ""
	m.estado = EstadoExploracao
	return true
}

// PortalAberto informa se o Portal de Descida ja foi aberto pela derrota do Boss.
func (m *Motor) PortalAberto() bool {
	return m.portalAberto
}

// OpcoesMelhoria retorna as 3 opcoes ativas de Level Up ou Marco.
func (m *Motor) OpcoesMelhoria() [3]OpcaoMelhoria {
	return m.opcoesMelhoria
}

// ItensLoja retorna o catalogo de 4 itens da Loja do Mercador do Abismo.
func (m *Motor) ItensLoja() [4]ItemLoja {
	return m.itensLoja
}

// MensagemLoja retorna a ultima mensagem de feedback da Loja.
func (m *Motor) MensagemLoja() string {
	return m.mensagemLoja
}
