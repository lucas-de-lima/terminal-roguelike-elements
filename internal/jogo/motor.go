package jogo

import (
	"math/rand/v2"
	"time"
)

const (
	LarguraMapaPadrao   = 80
	AlturaMapaPadrao    = 40
	DtMaximo            = 100 * time.Millisecond
	CooldownPassoPadrao = 75 * time.Millisecond
)

// EstadoJogo representa o estado atual da maquina de estados do jogo.
type EstadoJogo uint8

const (
	EstadoExploracao EstadoJogo = iota
	EstadoMenu
	EstadoLevelUp
	EstadoMarco
	EstadoLoja
	EstadoVitoria
	EstadoGameOver
)

// Direcao representa a orientacao cardinal do jogador ou de uma entidade.
type Direcao uint8

const (
	DirecaoNorte Direcao = iota
	DirecaoSul
	DirecaoLeste
	DirecaoOeste
)

// TipoAcao representa a intencao de entrada enviada ao motor em um tick.
type TipoAcao uint8

const (
	AcaoNenhuma TipoAcao = iota
	AcaoMoverNorte
	AcaoMoverSul
	AcaoMoverLeste
	AcaoMoverOeste
)

// Acao encapsula uma acao discreta do jogador para o tick atual.
type Acao struct {
	Tipo TipoAcao
}

// ConfigRun configura os parametros iniciais de uma run deterministica.
type ConfigRun struct {
	Seed        uint64
	LarguraMapa int
	AlturaMapa  int
}

// Jogador representa o estado atual do personagem controlado pelo jogador.
type Jogador struct {
	X             int
	Y             int
	Direcao       Direcao
	CooldownPasso time.Duration
	HP            int
	HPMax         int
}

// Motor encapsula toda a simulacao headless deterministica de uma run.
type Motor struct {
	rng           *rand.Rand
	seed          uint64
	estado        EstadoJogo
	ordemBiomas   [TotalAndares]Bioma
	andarAtual    int
	larguraMapa   int
	alturaMapa    int
	raioVisao     int
	mapa          Mapa
	jogador       Jogador
	tempoSimulado time.Duration
	passos        int
	eventosTick   []Evento
}

// NovaRun cria uma nova simulacao headless deterministica a partir de ConfigRun.
func NovaRun(cfg ConfigRun) *Motor {
	largura := cfg.LarguraMapa
	if largura <= 0 {
		largura = LarguraMapaPadrao
	}
	altura := cfg.AlturaMapa
	if altura <= 0 {
		altura = AlturaMapaPadrao
	}

	rng := rand.New(rand.NewPCG(cfg.Seed, cfg.Seed^0x9E3779B97F4A7C15))
	ordem := SortearBiomas(rng)
	mapa := GerarMapa(rng, ordem[0], 1, largura, altura)
	mapa.AtualizarVisibilidade(mapa.SpawnX, mapa.SpawnY, RaioVisaoPadrao)

	return &Motor{
		rng:         rng,
		seed:        cfg.Seed,
		estado:      EstadoExploracao,
		ordemBiomas: ordem,
		andarAtual:  1,
		larguraMapa: largura,
		alturaMapa:  altura,
		raioVisao:   RaioVisaoPadrao,
		mapa:        mapa,
		jogador: Jogador{
			X:       mapa.SpawnX,
			Y:       mapa.SpawnY,
			Direcao: DirecaoSul,
			HP:      100,
			HPMax:   100,
		},
		eventosTick: make([]Evento, 0, 8),
	}
}

// AvancarAndar desce para o proximo andar com o proximo bioma distinto da run.
func (m *Motor) AvancarAndar() bool {
	if m.andarAtual >= TotalAndares {
		return false
	}
	m.andarAtual++
	bioma := m.ordemBiomas[m.andarAtual-1]
	m.mapa = GerarMapa(m.rng, bioma, m.andarAtual, m.larguraMapa, m.alturaMapa)
	m.jogador.X = m.mapa.SpawnX
	m.jogador.Y = m.mapa.SpawnY
	m.jogador.CooldownPasso = 0
	m.mapa.AtualizarVisibilidade(m.jogador.X, m.jogador.Y, m.raioVisao)
	return true
}

// Avancar avanca a simulacao em dt (com clamp em [0, DtMaximo]) aplicando a acao recebida.
func (m *Motor) Avancar(dt time.Duration, acao Acao) []Evento {
	m.eventosTick = m.eventosTick[:0]

	if dt < 0 {
		dt = 0
	}
	if dt > DtMaximo {
		dt = DtMaximo
	}

	if m.estado != EstadoExploracao {
		return m.eventosTick
	}

	m.tempoSimulado += dt

	if m.jogador.CooldownPasso > 0 {
		m.jogador.CooldownPasso -= dt
		if m.jogador.CooldownPasso < 0 {
			m.jogador.CooldownPasso = 0
		}
	}

	if acao.Tipo != AcaoNenhuma && m.jogador.CooldownPasso == 0 {
		m.aplicarMovimento(acao.Tipo)
	}

	return m.eventosTick
}

func (m *Motor) aplicarMovimento(tipo TipoAcao) {
	dx, dy := 0, 0
	switch tipo {
	case AcaoMoverNorte:
		dy = -1
		m.jogador.Direcao = DirecaoNorte
	case AcaoMoverSul:
		dy = 1
		m.jogador.Direcao = DirecaoSul
	case AcaoMoverLeste:
		dx = 1
		m.jogador.Direcao = DirecaoLeste
	case AcaoMoverOeste:
		dx = -1
		m.jogador.Direcao = DirecaoOeste
	default:
		return
	}

	novoX := m.jogador.X + dx
	novoY := m.jogador.Y + dy

	if !m.mapa.Caminhavel(novoX, novoY) {
		m.eventosTick = append(m.eventosTick, Evento{
			Tipo: EventoColisaoParede,
			X:    novoX,
			Y:    novoY,
		})
		return
	}

	m.jogador.X = novoX
	m.jogador.Y = novoY
	m.jogador.CooldownPasso = CooldownPassoPadrao
	m.passos++
	m.mapa.AtualizarVisibilidade(m.jogador.X, m.jogador.Y, m.raioVisao)
	m.eventosTick = append(m.eventosTick, Evento{
		Tipo: EventoPassoJogador,
		X:    novoX,
		Y:    novoY,
	})
}

// Mapa retorna ponteiro read-only para o mapa atual (sem copiar o grid).
func (m *Motor) Mapa() *Mapa {
	return &m.mapa
}

// Jogador retorna uma copia por valor do estado atual do jogador.
func (m *Motor) Jogador() Jogador {
	return m.jogador
}

// Estado retorna o estado atual da maquina de estados.
func (m *Motor) Estado() EstadoJogo {
	return m.estado
}

// Seed retorna a semente deterministica da run atual.
func (m *Motor) Seed() uint64 {
	return m.seed
}

// OrdemBiomas retorna a sequencia de 3 biomas distintos sorteados para a run.
func (m *Motor) OrdemBiomas() [TotalAndares]Bioma {
	return m.ordemBiomas
}

// AndarAtual retorna o numero do andar atual (1 a TotalAndares).
func (m *Motor) AndarAtual() int {
	return m.andarAtual
}

// TempoSimulado retorna o tempo total simulado (com clamp aplicado).
func (m *Motor) TempoSimulado() time.Duration {
	return m.tempoSimulado
}

// Passos retorna a contagem de passos executados pelo jogador.
func (m *Motor) Passos() int {
	return m.passos
}
