package jogo

import (
	"testing"
	"time"
)

func TestNovaRunDeterminismoPorSeed(t *testing.T) {
	cfg := ConfigRun{Seed: 42}

	motorA := NovaRun(cfg)
	motorB := NovaRun(cfg)

	if motorA.Mapa().Largura != LarguraMapaPadrao || motorA.Mapa().Altura != AlturaMapaPadrao {
		t.Fatalf("dimensoes esperadas %dx%d, obtidas %dx%d",
			LarguraMapaPadrao, AlturaMapaPadrao, motorA.Mapa().Largura, motorA.Mapa().Altura)
	}

	if motorA.Jogador().X != motorB.Jogador().X || motorA.Jogador().Y != motorB.Jogador().Y {
		t.Fatalf("spawn deveria ser deterministico: A=(%d,%d) B=(%d,%d)",
			motorA.Jogador().X, motorA.Jogador().Y, motorB.Jogador().X, motorB.Jogador().Y)
	}

	if !motorA.Mapa().Caminhavel(motorA.Jogador().X, motorA.Jogador().Y) {
		t.Fatalf("spawn (%d,%d) precisa ser caminhavel", motorA.Jogador().X, motorA.Jogador().Y)
	}

	for y := 0; y < motorA.Mapa().Altura; y++ {
		for x := 0; x < motorA.Mapa().Largura; x++ {
			if motorA.Mapa().CelulaEm(x, y) != motorB.Mapa().CelulaEm(x, y) {
				t.Fatalf("divergencia no mapa deterministico em (%d,%d)", x, y)
			}
		}
	}

	motorOutro := NovaRun(ConfigRun{Seed: 999999})
	diferencas := 0
	for y := 0; y < motorA.Mapa().Altura; y++ {
		for x := 0; x < motorA.Mapa().Largura; x++ {
			if motorA.Mapa().CelulaEm(x, y) != motorOutro.Mapa().CelulaEm(x, y) {
				diferencas++
			}
		}
	}
	if diferencas == 0 {
		t.Fatalf("seeds diferentes deveriam gerar layouts diferentes")
	}
}

func TestMotorMovimentoEColisaoComParede(t *testing.T) {
	motor := NovaRun(ConfigRun{Seed: 123})

	spawnX := motor.Jogador().X
	spawnY := motor.Jogador().Y

	// Mover para o sul a partir do spawn (area livre 3x3 garantida) -> deve andar e emitir EventoPassoJogador.
	eventos := motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverSul})
	if motor.Jogador().X != spawnX || motor.Jogador().Y != spawnY+1 {
		t.Fatalf("jogador deveria ter movido para (%d,%d), obtido (%d,%d)",
			spawnX, spawnY+1, motor.Jogador().X, motor.Jogador().Y)
	}
	if motor.Jogador().Direcao != DirecaoSul {
		t.Fatalf("direcao esperada DirecaoSul, obtida %v", motor.Jogador().Direcao)
	}
	if len(eventos) == 0 || eventos[0].Tipo != EventoPassoJogador {
		t.Fatalf("esperado EventoPassoJogador, obtido %+v", eventos)
	}

	// Caminhar continuamente para o norte ate colidir com obstaculo ou borda norte.
	colidiu := false
	for i := 0; i < AlturaMapaPadrao+2; i++ {
		eventos = motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverNorte})
		if len(eventos) > 0 && eventos[0].Tipo == EventoColisaoParede {
			colidiu = true
			break
		}
	}
	if !colidiu {
		t.Fatalf("jogador deveria colidir com parede ou obstaculo ao caminhar para o norte")
	}

	posAntes := motor.Jogador()
	eventos = motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverNorte})
	if motor.Jogador().X != posAntes.X || motor.Jogador().Y != posAntes.Y {
		t.Fatalf("jogador nao deveria atravessar celula bloqueada")
	}
	if len(eventos) == 0 || eventos[0].Tipo != EventoColisaoParede {
		t.Fatalf("esperado EventoColisaoParede, obtido %+v", eventos)
	}
}

func TestMotorClampDtMaximo(t *testing.T) {
	motor := NovaRun(ConfigRun{Seed: 7})

	motor.Avancar(5*time.Second, Acao{})
	if motor.TempoSimulado() != DtMaximo {
		t.Fatalf("dt deveria sofrer clamp para %v, obtido %v", DtMaximo, motor.TempoSimulado())
	}

	motor.Avancar(-2*time.Second, Acao{})
	if motor.TempoSimulado() != DtMaximo {
		t.Fatalf("dt negativo deveria ser tratado como 0, obtido %v", motor.TempoSimulado())
	}
}
