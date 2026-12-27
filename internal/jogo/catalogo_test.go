package jogo

import (
	"testing"
	"time"
)

func TestMatrizComposicional15CombinacoesValidas(t *testing.T) {
	classes := TodasClasses()
	elementos := TodosElementos()

	if len(classes) != 3 {
		t.Fatalf("esperadas 3 classes, obtidas %d", len(classes))
	}
	if len(elementos) != 5 {
		t.Fatalf("esperados 5 elementos, obtidos %d", len(elementos))
	}

	combinacoesVistas := make(map[string]bool, 15)

	for _, c := range classes {
		for _, e := range elementos {
			motor := NovaRun(ConfigRun{
				Seed:     42,
				Classe:   c,
				Elemento: e,
			})
			j := motor.Jogador()

			if j.Classe != c || j.Elemento != e {
				t.Fatalf("combinacao (%v,%v) nao aplicada corretamente ao jogador: (%v,%v)", c, e, j.Classe, j.Elemento)
			}
			if j.Titulo == "" {
				t.Fatalf("combinacao (%v,%v) possui titulo vazio", c, e)
			}
			if combinacoesVistas[j.Titulo] {
				t.Fatalf("titulo duplicado na matriz 3x5: %q", j.Titulo)
			}
			combinacoesVistas[j.Titulo] = true

			if j.HPMax <= 0 || j.HP != j.HPMax {
				t.Fatalf("combinacao %q com HP invalido: %d/%d", j.Titulo, j.HP, j.HPMax)
			}
			if j.Ataque <= 0 || j.Defesa < 0 || j.Critico <= 0 || j.Critico >= 1 {
				t.Fatalf("combinacao %q com atributos invalidos: atk=%d def=%d crit=%f",
					j.Titulo, j.Ataque, j.Defesa, j.Critico)
			}
			if j.AtaqueBasico.Nome == "" || j.AtaqueBasico.Descricao == "" || j.AtaqueBasico.MultiplicadorDano <= 0 {
				t.Fatalf("combinacao %q sem ataque basico valido", j.Titulo)
			}

			nomesHab := make(map[string]bool, 3)
			for i, h := range j.Habilidades {
				if h.Nome == "" || h.Descricao == "" || h.Cooldown <= 0 || h.MultiplicadorDano <= 0 || h.Alcance <= 0 {
					t.Fatalf("combinacao %q habilidade %d invalida: %+v", j.Titulo, i+1, h)
				}
				if nomesHab[h.Nome] {
					t.Fatalf("combinacao %q possui habilidade duplicada: %q", j.Titulo, h.Nome)
				}
				nomesHab[h.Nome] = true
			}

			defElem := ObterElemento(e)
			if defElem.NomeEfeito == "" || defElem.DescricaoEfeito == "" {
				t.Fatalf("elemento %v sem efeito assinatura documentado", e)
			}
		}
	}

	if len(combinacoesVistas) != 15 {
		t.Fatalf("esperadas 15 combinacoes distintas, obtidas %d", len(combinacoesVistas))
	}
}

func TestCicloElementalCompleto25Pares(t *testing.T) {
	elementos := TodosElementos()
	vantagens := map[ElementoID]ElementoID{
		ElementoFogo:  ElementoVento,
		ElementoVento: ElementoRaio,
		ElementoRaio:  ElementoTerra,
		ElementoTerra: ElementoAgua,
		ElementoAgua:  ElementoFogo,
	}

	for _, atk := range elementos {
		for _, def := range elementos {
			obtido := MultiplicadorElemental(atk, def)
			esperado := 1.00
			if vantagens[atk] == def {
				esperado = 1.30
			} else if vantagens[def] == atk {
				esperado = 0.70
			}
			if obtido != esperado {
				t.Fatalf("MultiplicadorElemental(%v -> %v): esperado %.2f, obtido %.2f",
					atk, def, esperado, obtido)
			}
		}
	}
}

func TestCatalogoImutabilidadeEFreezeEmEstadoMenu(t *testing.T) {
	// Mutar copia retornada nao pode afetar chamadas subsequentes.
	c1 := ObterClasse(ClasseGuerreiro)
	nomeOriginal := c1.Nome
	habOriginal := c1.Habilidades[0].Nome
	c1.Nome = "Corrompido"
	c1.Habilidades[0].Nome = "Hackeada"

	c2 := ObterClasse(ClasseGuerreiro)
	if c2.Nome != nomeOriginal || c2.Habilidades[0].Nome != habOriginal {
		t.Fatalf("catalogo nao deveria sofrer mutacao externa")
	}

	// Em EstadoMenu, Avancar nao pode mover jogador nem avancar tempoSimulado.
	motor := NovaRun(ConfigRun{Seed: 42, IniciarNoMenu: true})
	if motor.Estado() != EstadoMenu {
		t.Fatalf("esperado EstadoMenu, obtido %v", motor.Estado())
	}
	posInicial := motor.Jogador()
	eventos := motor.Avancar(50*time.Millisecond, Acao{Tipo: AcaoMoverSul})
	if len(eventos) != 0 {
		t.Fatalf("em EstadoMenu nao deveria emitir eventos de mundo, obtido %+v", eventos)
	}
	if motor.TempoSimulado() != 0 {
		t.Fatalf("em EstadoMenu tempoSimulado deveria permanecer 0, obtido %v", motor.TempoSimulado())
	}
	if motor.Jogador().X != posInicial.X || motor.Jogador().Y != posInicial.Y {
		t.Fatalf("em EstadoMenu jogador nao deveria se mover")
	}

	// Confirmar selecao transiciona para EstadoExploracao com a combinacao escolhida.
	motor.IniciarExploracao(ClasseLadino, ElementoRaio)
	if motor.Estado() != EstadoExploracao {
		t.Fatalf("esperado EstadoExploracao apos IniciarExploracao, obtido %v", motor.Estado())
	}
	if motor.Jogador().Classe != ClasseLadino || motor.Jogador().Elemento != ElementoRaio {
		t.Fatalf("esperado Ladino + Raio, obtido %v + %v", motor.Jogador().Classe, motor.Jogador().Elemento)
	}
}
