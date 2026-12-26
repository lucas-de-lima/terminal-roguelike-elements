package jogo

// TipoEvento identifica o tipo de evento emitido pela simulacao a cada tick.
type TipoEvento uint8

const (
	EventoNenhum TipoEvento = iota
	EventoPassoJogador
	EventoColisaoParede
)

// Evento representa um acontecimento tipado do mundo de jogo, pronto para
// alimentar VFX no pacote render e audio em versoes futuras.
type Evento struct {
	Tipo TipoEvento
	X    int
	Y    int
}
