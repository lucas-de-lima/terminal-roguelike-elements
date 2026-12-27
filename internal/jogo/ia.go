package jogo

import (
	"math/rand/v2"
	"time"
)

// TierInimigo classifica o papel do inimigo sem string-typing.
type TierInimigo uint8

const (
	TierComum TierInimigo = iota
	TierMiniBoss
	TierBoss
)

// EstadoIA representa a maquina de estados finitos (FSM) dos inimigos no grid.
type EstadoIA uint8

const (
	EstadoIAPatrulha EstadoIA = iota
	EstadoIAPerseguicao
	EstadoIATelegrafia
	EstadoIAAtaque
	EstadoIARecuperacao
)

// Inimigo representa um adversario em tempo real no grid com FSM telegrafada.
type Inimigo struct {
	ID                  int
	Nome                string
	Tier                TierInimigo
	Elemento            ElementoID
	X                   int
	Y                   int
	HP                  int
	HPMax               int
	Ataque              int
	Defesa              int
	EstadoIA            EstadoIA
	TimerEstado         time.Duration
	CooldownPasso       time.Duration
	CelulasTelegrafadas []Ponto
	DuracaoTelegrafia   time.Duration
	TempoQueimadura     time.Duration
	TickQueimadura      time.Duration
	DanoQueimadura      int
	TempoAtordoado      time.Duration
	TempoLentidao       time.Duration
	Vivo                bool
}

const (
	raioDeteccaoComum    = 8
	raioDeteccaoBoss     = 11
	raioDesistencia      = 14
	duracaoTelegrafiaStd = 650 * time.Millisecond
	duracaoTelegrafiaBss = 750 * time.Millisecond
	duracaoRecuperacao   = 550 * time.Millisecond
	intervaloPatrulha    = 750 * time.Millisecond
	intervaloPassoIA     = 380 * time.Millisecond
)

// GerarInimigosAndar cria inimigos comuns, 1 mini-boss e 1 boss de forma deterministica.
func GerarInimigosAndar(rng *rand.Rand, mapa *Mapa, andar int) []Inimigo {
	escala := 1.0 + float64(andar-1)*0.35
	inimigos := make([]Inimigo, 0, 10)
	proxID := 1

	ocupado := func(x, y int) bool {
		if x == mapa.SpawnX && y == mapa.SpawnY {
			return true
		}
		if x == mapa.BossPonto.X && y == mapa.BossPonto.Y {
			return true
		}
		for _, in := range inimigos {
			if in.X == x && in.Y == y {
				return true
			}
		}
		return false
	}

	// 1) Boss do andar no ponto dedicado.
	elemBoss := ElementoID(rng.IntN(len(TodosElementos())))
	hpBoss := int(float64(140) * escala)
	inimigos = append(inimigos, Inimigo{
		ID:                proxID,
		Nome:              nomeBossPorBioma(mapa.Bioma, andar),
		Tier:              TierBoss,
		Elemento:          elemBoss,
		X:                 mapa.BossPonto.X,
		Y:                 mapa.BossPonto.Y,
		HP:                hpBoss,
		HPMax:             hpBoss,
		Ataque:            int(float64(20) * escala),
		Defesa:            int(float64(6) * escala),
		EstadoIA:          EstadoIAPatrulha,
		DuracaoTelegrafia: duracaoTelegrafiaBss,
		Vivo:              true,
	})
	proxID++

	// 2) Mini-Boss proximo ao ultimo bau intermediario (se houver).
	if len(mapa.Baus) > 0 {
		ref := mapa.Baus[len(mapa.Baus)-1]
		mx, my := buscarCelulaLivreProxima(mapa, ref.X, ref.Y, ocupado)
		if mx > 0 {
			elemMini := ElementoID(rng.IntN(len(TodosElementos())))
			hpMini := int(float64(85) * escala)
			inimigos = append(inimigos, Inimigo{
				ID:                proxID,
				Nome:              "Guardião " + ObterElemento(elemMini).Adjetivo,
				Tier:              TierMiniBoss,
				Elemento:          elemMini,
				X:                 mx,
				Y:                 my,
				HP:                hpMini,
				HPMax:             hpMini,
				Ataque:            int(float64(15) * escala),
				Defesa:            int(float64(4) * escala),
				EstadoIA:          EstadoIAPatrulha,
				DuracaoTelegrafia: duracaoTelegrafiaBss,
				Vivo:              true,
			})
			proxID++
		}
	}

	// 3) Inimigos comuns espalhados em celulas caminhaveis a distancia >= 6 do spawn.
	alvoComuns := 6 + andar
	for tent := 0; tent < 160 && len(inimigos) < alvoComuns+2; tent++ {
		x := 2 + rng.IntN(maxInt(1, mapa.Largura-4))
		y := 2 + rng.IntN(maxInt(1, mapa.Altura-4))
		if !mapa.Caminhavel(x, y) || ocupado(x, y) {
			continue
		}
		if absInt(x-mapa.SpawnX)+absInt(y-mapa.SpawnY) < 6 {
			continue
		}
		elem := ElementoID(rng.IntN(len(TodosElementos())))
		hp := int(float64(45) * escala)
		inimigos = append(inimigos, Inimigo{
			ID:                proxID,
			Nome:              nomeInimigoComum(mapa.Bioma, elem),
			Tier:              TierComum,
			Elemento:          elem,
			X:                 x,
			Y:                 y,
			HP:                hp,
			HPMax:             hp,
			Ataque:            int(float64(11) * escala),
			Defesa:            int(float64(2) * escala),
			EstadoIA:          EstadoIAPatrulha,
			DuracaoTelegrafia: duracaoTelegrafiaStd,
			Vivo:              true,
		})
		proxID++
	}

	return inimigos
}

func nomeBossPorBioma(b Bioma, andar int) string {
	if andar == TotalAndares {
		return "Arconte Primordial do Abismo"
	}
	switch b {
	case BiomaForjaAbissal:
		return "Titã da Forja"
	case BiomaPantanoMiasmatico:
		return "Hidra Miasmática"
	default:
		return "Lorde Glacial"
	}
}

func nomeInimigoComum(b Bioma, e ElementoID) string {
	adj := ObterElemento(e).Adjetivo
	switch b {
	case BiomaForjaAbissal:
		return "Autômato " + adj
	case BiomaPantanoMiasmatico:
		return "Espreitador " + adj
	default:
		return "Espectro " + adj
	}
}

func buscarCelulaLivreProxima(mapa *Mapa, cx, cy int, ocupado func(int, int) bool) (int, int) {
	for r := 1; r <= 3; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				nx, ny := cx+dx, cy+dy
				if mapa.Caminhavel(nx, ny) && !ocupado(nx, ny) {
					return nx, ny
				}
			}
		}
	}
	return -1, -1
}

func (m *Motor) atualizarInimigos(dt time.Duration) {
	for i := range m.inimigos {
		if m.estado != EstadoExploracao {
			break
		}
		in := &m.inimigos[i]
		if !in.Vivo {
			continue
		}

		// 1) Processar DoT de Queimadura (Fogo).
		if in.TempoQueimadura > 0 {
			in.TempoQueimadura -= dt
			in.TickQueimadura -= dt
			if in.TickQueimadura <= 0 {
				in.TickQueimadura = 500 * time.Millisecond
				dano := in.DanoQueimadura
				if dano < 1 {
					dano = 1
				}
				m.aplicarDanoEmInimigo(in, dano, false, 1.0, ElementoFogo)
				if !in.Vivo {
					continue
				}
			}
		}

		// 2) Processar Atordoamento (Terra) e Lentidao (Agua).
		if in.TempoAtordoado > 0 {
			in.TempoAtordoado -= dt
			if in.TempoAtordoado < 0 {
				in.TempoAtordoado = 0
			}
			continue
		}

		dtEfetivo := dt
		if in.TempoLentidao > 0 {
			in.TempoLentidao -= dt
			if in.TempoLentidao < 0 {
				in.TempoLentidao = 0
			}
			dtEfetivo = dt / 2
		}

		m.avancarFSMInimigo(in, dtEfetivo)
	}
}

func (m *Motor) avancarFSMInimigo(in *Inimigo, dt time.Duration) {
	distManh := absInt(m.jogador.X-in.X) + absInt(m.jogador.Y-in.Y)
	raioDeteccao := raioDeteccaoComum
	alcanceAtaque := 2
	if in.Tier == TierBoss {
		raioDeteccao = raioDeteccaoBoss
		alcanceAtaque = 3
	}

	if in.CooldownPasso > 0 {
		in.CooldownPasso -= dt
		if in.CooldownPasso < 0 {
			in.CooldownPasso = 0
		}
	}

	switch in.EstadoIA {
	case EstadoIAPatrulha:
		if distManh <= raioDeteccao {
			in.EstadoIA = EstadoIAPerseguicao
			in.TimerEstado = 0
			return
		}
		in.TimerEstado -= dt
		if in.TimerEstado <= 0 {
			in.TimerEstado = intervaloPatrulha
			dirs := [4]Ponto{{0, -1}, {0, 1}, {1, 0}, {-1, 0}}
			d := dirs[m.rng.IntN(4)]
			m.moverInimigoSeLivre(in, in.X+d.X, in.Y+d.Y)
		}

	case EstadoIAPerseguicao:
		if distManh > raioDesistencia {
			in.EstadoIA = EstadoIAPatrulha
			in.TimerEstado = intervaloPatrulha
			return
		}
		if distManh <= alcanceAtaque && m.mapa.temLinhaDeVisao(in.X, in.Y, m.jogador.X, m.jogador.Y) {
			in.CelulasTelegrafadas = m.calcularCelulasTelegrafadas(in)
			dur := in.DuracaoTelegrafia
			if dur <= 0 {
				dur = duracaoTelegrafiaStd
			}
			in.TimerEstado = dur
			in.EstadoIA = EstadoIATelegrafia
			m.eventosTick = append(m.eventosTick, Evento{
				Tipo:     EventoTelegrafia,
				X:        m.jogador.X,
				Y:        m.jogador.Y,
				OrigemX:  in.X,
				OrigemY:  in.Y,
				Elemento: in.Elemento,
				AlvoID:   in.ID,
			})
			return
		}
		if in.CooldownPasso == 0 {
			m.passoInimigoEmDirecaoAoJogador(in)
			in.CooldownPasso = intervaloPassoIA
		}

	case EstadoIATelegrafia:
		in.TimerEstado -= dt
		if in.TimerEstado <= 0 {
			in.EstadoIA = EstadoIAAtaque
			m.executarAtaqueInimigo(in)
		}

	case EstadoIAAtaque:
		m.executarAtaqueInimigo(in)

	case EstadoIARecuperacao:
		in.TimerEstado -= dt
		if in.TimerEstado <= 0 {
			if distManh <= raioDesistencia {
				in.EstadoIA = EstadoIAPerseguicao
			} else {
				in.EstadoIA = EstadoIAPatrulha
			}
		}
	}
}

func (m *Motor) calcularCelulasTelegrafadas(in *Inimigo) []Ponto {
	celulas := make([]Ponto, 0, 5)
	alvo := Ponto{X: m.jogador.X, Y: m.jogador.Y}
	celulas = append(celulas, alvo)

	if in.Tier == TierBoss {
		// Boss telegrafa cruz ao redor do alvo (mais dramatico, ainda 100% esquivavel na diagonal/fora).
		offsets := [4]Ponto{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
		for _, o := range offsets {
			px, py := alvo.X+o.X, alvo.Y+o.Y
			if m.mapa.Caminhavel(px, py) && m.mapa.temLinhaDeVisao(in.X, in.Y, px, py) {
				celulas = append(celulas, Ponto{X: px, Y: py})
			}
		}
	} else if in.Tier == TierMiniBoss {
		// Mini-boss telegrafa alvo + celula adjacente na direcao do golpe.
		dx := sinalInt(alvo.X - in.X)
		dy := sinalInt(alvo.Y - in.Y)
		px, py := alvo.X+dx, alvo.Y+dy
		if m.mapa.Caminhavel(px, py) && m.mapa.temLinhaDeVisao(in.X, in.Y, px, py) {
			celulas = append(celulas, Ponto{X: px, Y: py})
		}
	}
	return celulas
}

func (m *Motor) executarAtaqueInimigo(in *Inimigo) {
	acertou := false
	for _, p := range in.CelulasTelegrafadas {
		if p.X == m.jogador.X && p.Y == m.jogador.Y {
			acertou = true
			break
		}
	}
	if acertou {
		mult := MultiplicadorElemental(in.Elemento, m.jogador.Elemento)
		danoBruto := float64(maxInt(1, in.Ataque-m.jogador.Defesa/2)) * mult
		dano := maxInt(1, int(danoBruto+0.5))
		m.aplicarDanoNoJogador(dano, in.Elemento, mult, EventoDanoRecebido)
	}

	in.CelulasTelegrafadas = in.CelulasTelegrafadas[:0]
	in.TimerEstado = duracaoRecuperacao
	in.EstadoIA = EstadoIARecuperacao
}

func (m *Motor) passoInimigoEmDirecaoAoJogador(in *Inimigo) {
	dx := sinalInt(m.jogador.X - in.X)
	dy := sinalInt(m.jogador.Y - in.Y)

	if absInt(m.jogador.X-in.X) >= absInt(m.jogador.Y-in.Y) {
		if dx != 0 && m.moverInimigoSeLivre(in, in.X+dx, in.Y) {
			return
		}
		if dy != 0 {
			m.moverInimigoSeLivre(in, in.X, in.Y+dy)
		}
	} else {
		if dy != 0 && m.moverInimigoSeLivre(in, in.X, in.Y+dy) {
			return
		}
		if dx != 0 {
			m.moverInimigoSeLivre(in, in.X+dx, in.Y)
		}
	}
}

func (m *Motor) moverInimigoSeLivre(in *Inimigo, nx, ny int) bool {
	if !m.mapa.Caminhavel(nx, ny) {
		return false
	}
	if nx == m.jogador.X && ny == m.jogador.Y {
		return false
	}
	for i := range m.inimigos {
		outro := &m.inimigos[i]
		if outro.Vivo && outro.ID != in.ID && outro.X == nx && outro.Y == ny {
			return false
		}
	}
	in.X = nx
	in.Y = ny
	return true
}

func sinalInt(v int) int {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}
