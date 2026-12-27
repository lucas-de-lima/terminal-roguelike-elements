package jogo

// TipoEvento identifica o tipo de evento emitido pela simulacao a cada tick.
type TipoEvento uint8

const (
	EventoNenhum TipoEvento = iota
	EventoPassoJogador
	EventoColisaoParede
	EventoAtaqueExecutado
	EventoDanoCausado
	EventoEfeitoElemental
	EventoDanoRecebido
	EventoCura
	EventoInimigoAbatido
	EventoTelegrafia
	EventoDanoPerigo
	EventoBauAberto
	EventoCristalColetado
	EventoSubiuNivel
	EventoPortalAberto
	EventoVitoria
	EventoGameOver
)

// Evento representa um acontecimento tipado do mundo de jogo, pronto para
// alimentar VFX no pacote render (US-05) e audio em versoes futuras (V2).
type Evento struct {
	Tipo              TipoEvento
	X                 int
	Y                 int
	OrigemX           int
	OrigemY           int
	Valor             int
	Critico           bool
	MultiplicadorElem float64
	Elemento          ElementoID
	Efeito            TipoEfeitoElemental
	AlvoID            int
	Forma             FormaHabilidade
}
