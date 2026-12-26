package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"rogue-like/internal/jogo"
)

const TTLInputPadrao = 120 * time.Millisecond

// BufferInput implementa um buffer de entrada de 1 slot (last-wins) com TTL,
// descartando rajadas de key-repeat do SO sem efeito patinacao.
type BufferInput struct {
	acao         jogo.Acao
	pendente     bool
	registradoEm time.Time
	ttl          time.Duration
}

// NovoBufferInput cria um buffer de 1 slot com tempo de expiracao configuravel.
func NovoBufferInput(ttl time.Duration) *BufferInput {
	if ttl <= 0 {
		ttl = TTLInputPadrao
	}
	return &BufferInput{ttl: ttl}
}

// Registrar substitui o slot unico pela acao mais recente (last-wins).
func (b *BufferInput) Registrar(acao jogo.Acao, agora time.Time) {
	if acao.Tipo == jogo.AcaoNenhuma {
		return
	}
	b.acao = acao
	b.pendente = true
	b.registradoEm = agora
}

// Consumir devolve e limpa a acao pendente se ainda estiver dentro do TTL.
func (b *BufferInput) Consumir(agora time.Time) jogo.Acao {
	if !b.pendente {
		return jogo.Acao{}
	}
	b.pendente = false
	if agora.Sub(b.registradoEm) > b.ttl {
		return jogo.Acao{}
	}
	return b.acao
}

// TraduzirTecla converte teclas direcionais (WASD / setas) em Acao do motor.
func TraduzirTecla(msg tea.KeyMsg) (jogo.Acao, bool) {
	switch msg.String() {
	case "w", "W", "up":
		return jogo.Acao{Tipo: jogo.AcaoMoverNorte}, true
	case "s", "S", "down":
		return jogo.Acao{Tipo: jogo.AcaoMoverSul}, true
	case "d", "D", "right":
		return jogo.Acao{Tipo: jogo.AcaoMoverLeste}, true
	case "a", "A", "left":
		return jogo.Acao{Tipo: jogo.AcaoMoverOeste}, true
	default:
		return jogo.Acao{}, false
	}
}
