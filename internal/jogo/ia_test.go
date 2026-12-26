package jogo

import (
	"testing"
	"time"
)

func TestFSMInimigaCompletaEsquivaEDanoTelegrafado(t *testing.T) {
	motor := NovaRun(ConfigRun{
		Seed:     55,
		Classe:   ClasseGuerreiro,
		Elemento: ElementoAgua,
	})
	j := motor.Jogador()

	// Inimigo em EstadoIAPatrulha a 3 celulas do jogador (dentro do raio de deteccao).
	motor.DefinirInimigos([]Inimigo{
		{
			ID:       1,
			Nome:     "Sentinela",
			Tier:     TierComum,
			Elemento: ElementoFogo,
			X:        j.X + 3,
			Y:        j.Y,
			HP:       80,
			HPMax:    80,
			Ataque:   18,
			Defesa:   2,
			EstadoIA: EstadoIAPatrulha,
			Vivo:     true,
		},
	})

	viuPerseguicao := false
	viuTelegrafia := false
	viuRecuperacao := false
	emitiuTelegrafia := false
	emitiuDanoRecebido := false
	hpInicial := motor.Jogador().HP

	// Ficar parado: FSM deve percorrer Patrulha -> Perseguicao -> Telegrafia -> Ataque -> Recuperacao e acertar!
	for i := 0; i < 40; i++ {
		evs := motor.Avancar(100*time.Millisecond, Acao{})
		for _, ev := range evs {
			if ev.Tipo == EventoTelegrafia {
				emitiuTelegrafia = true
			}
			if ev.Tipo == EventoDanoRecebido {
				emitiuDanoRecebido = true
			}
		}
		est := motor.Inimigos()[0].EstadoIA
		if est == EstadoIAPerseguicao {
			viuPerseguicao = true
		}
		if est == EstadoIATelegrafia {
			viuTelegrafia = true
			if len(motor.Inimigos()[0].CelulasTelegrafadas) == 0 {
				t.Fatalf("em EstadoIATelegrafia inimigo deve publicar CelulasTelegrafadas")
			}
		}
		if est == EstadoIARecuperacao {
			viuRecuperacao = true
			break
		}
	}

	if !viuPerseguicao || !viuTelegrafia || !viuRecuperacao || !emitiuTelegrafia {
		t.Fatalf("FSM incompleta: pers=%v tel=%v rec=%v evTel=%v",
			viuPerseguicao, viuTelegrafia, viuRecuperacao, emitiuTelegrafia)
	}
	if !emitiuDanoRecebido || motor.Jogador().HP >= hpInicial {
		t.Fatalf("permanecer na celula telegrafada deveria causar dano ao jogador")
	}

	// Agora testar esquiva: quando inimigo entra em Telegrafia, jogador sai das celulas telegrafadas e evita dano!
	motor2 := NovaRun(ConfigRun{Seed: 55, Classe: ClasseLadino, Elemento: ElementoVento})
	j2 := motor2.Jogador()
	motor2.DefinirInimigos([]Inimigo{
		{
			ID:       2,
			Nome:     "Sentinela",
			Tier:     TierComum,
			Elemento: ElementoFogo,
			X:        j2.X + 1,
			Y:        j2.Y,
			HP:       80,
			HPMax:    80,
			Ataque:   20,
			Defesa:   2,
			EstadoIA: EstadoIAPerseguicao,
			Vivo:     true,
		},
	})

	hpAntesEsquiva := motor2.Jogador().HP
	esquivou := false
	for i := 0; i < 20; i++ {
		var acao Acao
		if motor2.Inimigos()[0].EstadoIA == EstadoIATelegrafia && !esquivou {
			// Esquivar para o oeste (para longe da celula telegrafada).
			acao = Acao{Tipo: AcaoMoverOeste}
			esquivou = true
		}
		evs := motor2.Avancar(100*time.Millisecond, acao)
		for _, ev := range evs {
			if ev.Tipo == EventoDanoRecebido {
				t.Fatalf("jogador que esquivou das celulas telegrafadas nao deveria sofrer dano")
			}
		}
		if motor2.Inimigos()[0].EstadoIA == EstadoIARecuperacao {
			break
		}
	}
	if !esquivou {
		t.Fatalf("inimigo deveria ter entrado em telegrafia para permitir esquiva")
	}
	if motor2.Jogador().HP != hpAntesEsquiva {
		t.Fatalf("HP deveria permanecer intacto apos esquiva justa")
	}
}

func TestInimigoNaoTelegrafaAtravesDeParede(t *testing.T) {
	motor := NovaRun(ConfigRun{Seed: 55, Classe: ClasseGuerreiro, Elemento: ElementoAgua})
	j := motor.Jogador()

	// Colocar uma parede solida imediatamente a leste do jogador e inimigo logo atras (dist Manhattan = 2).
	motor.mapa.definirCelulaSegura(j.X+1, j.Y, CelulaParede)
	motor.mapa.definirCelulaSegura(j.X+2, j.Y, CelulaChao)

	motor.DefinirInimigos([]Inimigo{
		{
			ID:       99,
			Nome:     "SentinelaBloqueado",
			Tier:     TierComum,
			Elemento: ElementoFogo,
			X:        j.X + 2,
			Y:        j.Y,
			HP:       80,
			HPMax:    80,
			Ataque:   25,
			Defesa:   2,
			EstadoIA: EstadoIAPerseguicao,
			Vivo:     true,
		},
	})

	hpInicial := motor.Jogador().HP
	for i := 0; i < 15; i++ {
		evs := motor.Avancar(100*time.Millisecond, Acao{})
		if motor.Inimigos()[0].EstadoIA == EstadoIATelegrafia {
			t.Fatalf("inimigo nao deveria entrar em telegrafia atraves de parede solida")
		}
		for _, ev := range evs {
			if ev.Tipo == EventoDanoRecebido {
				t.Fatalf("inimigo nao deveria causar dano atraves de parede solida")
			}
		}
	}
	if motor.Jogador().HP != hpInicial {
		t.Fatalf("HP do jogador nao deveria mudar atraves da parede")
	}
}
