package render

import (
	"strings"
	"testing"
	"time"

	"rogue-like/internal/jogo"
)

func luminancia(c RGB) float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}

func TestShimmerVariacaoTemporal24Bit(t *testing.T) {
	grad := ShimmerUltrathink()

	c0 := grad.Amostrar(4, 2, 0.0, 0.8)
	c1 := grad.Amostrar(4, 2, 0.45, 0.8)
	c2 := grad.Amostrar(4, 2, 0.90, 0.8)

	if c0 == c1 && c1 == c2 {
		t.Fatalf("shimmer deveria variar ao longo do tempo, mas permaneceu estatico em %+v", c0)
	}
}

func TestRenderizarTextoShimmerANSISanitizacaoENilGradiente(t *testing.T) {
	// Gradiente nil nao pode causar panic e payloads OSC 52 / CSI devem ser bloqueados.
	saida := RenderizarTextoShimmerANSI("\x1b]52;c;YWJj\x07\x1b[2JROGUELIKE", nil, 0.25)
	if strings.Contains(saida, "\x1b]") || strings.Contains(saida, "\x07") || strings.Contains(saida, "\x1b[2J") {
		t.Fatalf("payload ANSI/OSC vazou em RenderizarTextoShimmerANSI")
	}
	if !strings.HasSuffix(saida, "\x1b[0m") {
		t.Fatalf("RenderizarTextoShimmerANSI deveria encerrar com reset \\x1b[0m")
	}
	if !strings.Contains(removerSGR(saida), "ROGUELIKE") {
		t.Fatalf("texto legitimo deveria ser preservado")
	}

	// Todos os 5 elementos possuem gradiente e cor assinatura validos.
	for _, eid := range jogo.TodosElementos() {
		grad := ShimmerElemento(eid)
		cor := grad.Amostrar(2, 1, 0.3, 0.8)
		if cor == (RGB{}) {
			t.Fatalf("ShimmerElemento(%v) retornou RGB zerado", eid)
		}
		if CorElemento(eid) == (RGB{}) {
			t.Fatalf("CorElemento(%v) retornou RGB zerado", eid)
		}
	}
}

func TestIluminacaoFalloffRadialENevoa(t *testing.T) {
	base := RGB{R: 200, G: 180, B: 160}
	ambiente := RGB{R: 8, G: 10, B: 16}

	fatorPerto := CalcularFatorLuz(1, 0, 11.0)
	fatorLonge := CalcularFatorLuz(9, 0, 11.0)
	if fatorPerto <= fatorLonge {
		t.Fatalf("fator de luz perto (%f) deveria ser maior que longe (%f)", fatorPerto, fatorLonge)
	}

	corVisivelPerto := AplicarIluminacao(base, jogo.VisibilidadeVisivel, fatorPerto, ambiente)
	corVisivelLonge := AplicarIluminacao(base, jogo.VisibilidadeVisivel, fatorLonge, ambiente)
	corExplorada := AplicarIluminacao(base, jogo.VisibilidadeExplorada, 0, ambiente)
	corOculta := AplicarIluminacao(base, jogo.VisibilidadeOculta, 0, ambiente)

	lumPerto := luminancia(corVisivelPerto)
	lumLonge := luminancia(corVisivelLonge)
	lumExp := luminancia(corExplorada)
	lumOculta := luminancia(corOculta)

	if !(lumPerto > lumLonge && lumLonge > lumExp && lumExp > lumOculta) {
		t.Fatalf("hierarquia de luminancia violada: perto=%.1f longe=%.1f explorada=%.1f oculta=%.1f",
			lumPerto, lumLonge, lumExp, lumOculta)
	}
}

func removerSGR(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	emEscape := false
	for i := 0; i < len(s); i++ {
		if emEscape {
			if s[i] == 'm' {
				emEscape = false
			}
			continue
		}
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			emEscape = true
			i++
			continue
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}

func TestCompositorHUDCompactoBiomasEBussolaSemEmojis(t *testing.T) {
	motor := jogo.NovaRun(jogo.ConfigRun{Seed: 42})
	comp := NovoCompositor(120, 40)

	for andar := 1; andar <= jogo.TotalAndares; andar++ {
		frame := comp.ComporFrame(motor, 120, 40, 30, time.Duration(andar)*350*time.Millisecond)
		visivel := removerSGR(frame)

		if !strings.Contains(visivel, motor.Mapa().Bioma.Nome()) {
			t.Fatalf("HUD deveria exibir o nome do bioma %q no andar %d", motor.Mapa().Bioma.Nome(), andar)
		}
		esperadoAndar := "1/3"
		if andar == 2 {
			esperadoAndar = "2/3"
		} else if andar == 3 {
			esperadoAndar = "3/3"
		}
		if !strings.Contains(visivel, esperadoAndar) {
			t.Fatalf("HUD deveria exibir indicador de andar %q", esperadoAndar)
		}
		if !strings.Contains(visivel, "HP") {
			t.Fatalf("HUD deveria exibir barra de HP")
		}
		if !strings.Contains(visivel, "Boss") {
			t.Fatalf("HUD deveria exibir bussola do Boss")
		}
		if len(frame) >= 30*1024 {
			t.Fatalf("frame serializado excedeu teto de 30 KB: %d bytes", len(frame))
		}

		for _, r := range visivel {
			if (r >= 0x1F000 && r <= 0x1FAFF) || r == 0xFE0F {
				t.Fatalf("emoji detectado no frame do bioma %s: U+%04X", motor.Mapa().Bioma.Nome(), r)
			}
		}

		if andar < jogo.TotalAndares {
			motor.AvancarAndar()
		}
	}
}

func BenchmarkRenderFrame(b *testing.B) {
	motor := jogo.NovaRun(jogo.ConfigRun{Seed: 42, Classe: jogo.ClasseMago, Elemento: jogo.ElementoRaio})
	comp := NovoCompositor(120, 40)
	j := motor.Jogador()
	// Ativar particulas, dano flutuante e screen shake para benchmark realista.
	comp.ProcessarEventos([]jogo.Evento{
		{Tipo: jogo.EventoAtaqueExecutado, OrigemX: j.X, OrigemY: j.Y, X: j.X + 3, Y: j.Y, Elemento: jogo.ElementoRaio},
		{Tipo: jogo.EventoDanoCausado, X: j.X + 2, Y: j.Y, Valor: 42, Critico: true, MultiplicadorElem: 1.30, Elemento: jogo.ElementoRaio},
		{Tipo: jogo.EventoInimigoAbatido, X: j.X + 2, Y: j.Y, Elemento: jogo.ElementoTerra},
	})
	// Warmup para estabilizar capacidade do buffer.
	frame := comp.ComporFrame(motor, 120, 40, 30, 0)
	b.ReportMetric(float64(len(frame)), "bytes/frame")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tempo := time.Duration(i) * 33 * time.Millisecond
		frame = comp.ComporFrame(motor, 120, 40, 30, tempo)
	}
	_ = frame
}
