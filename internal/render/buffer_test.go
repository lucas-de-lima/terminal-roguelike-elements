package render

import (
	"strings"
	"testing"

	"rogue-like/internal/jogo"
)

func TestBufferSanitizacaoAntiOSC52ECSI(t *testing.T) {
	buf := NovoBufferCelulas(40, 3)
	fg := RGB{R: 220, G: 220, B: 230}
	bg := RGB{R: 15, G: 18, B: 24}
	buf.Limpar(bg)

	// Injecao OSC 52 (tentativa de escrita na area de transferencia) e CSI (clear screen).
	payloadOSC52 := "\x1b]52;c;YWJjZA==\x07TEXTO"
	payloadCSI := "\x1b[2J\x1b[HPERIGO"

	buf.EscreverTexto(0, 0, payloadOSC52, fg, bg, EstiloNenhum)
	buf.EscreverTexto(0, 1, payloadCSI, fg, bg, EstiloNenhum)
	buf.DefinirCelula(0, 2, '\x1b', fg, bg, EstiloNenhum)
	buf.DefinirCelula(1, 2, '\x07', fg, bg, EstiloNenhum)
	buf.DefinirCelula(2, 2, '\x7f', fg, bg, EstiloNenhum)
	buf.DefinirCelula(3, 2, rune(0x9b), fg, bg, EstiloNenhum) // C1 CSI

	saida := buf.Renderizar()

	if strings.Contains(saida, "\x1b]") {
		t.Fatalf("payload OSC 52 vazou na saida serializada")
	}
	if strings.Contains(saida, "\x07") {
		t.Fatalf("caractere BEL (0x07) vazou na saida serializada")
	}
	if strings.Contains(saida, "\x1b[2J") || strings.Contains(saida, "\x1b[H") {
		t.Fatalf("payload CSI vazou na saida serializada")
	}
	if strings.ContainsRune(saida, '\x7f') || strings.ContainsRune(saida, rune(0x9b)) {
		t.Fatalf("runas DEL ou C1 vazaram na saida serializada")
	}
	if !strings.Contains(saida, "TEXTO") || !strings.Contains(saida, "PERIGO") {
		t.Fatalf("texto legitimo apos payload deveria ser preservado")
	}
}

func TestBufferCompressaoSGRETerminadorPorLinha(t *testing.T) {
	buf := NovoBufferCelulas(10, 2)
	fg := RGB{R: 100, G: 150, B: 200}
	bg := RGB{R: 10, G: 20, B: 30}
	buf.Limpar(bg)
	buf.EscreverTexto(0, 0, "AAAAAAAAAA", fg, bg, EstiloNenhum)
	buf.EscreverTexto(0, 1, "BBBBBBBBBB", fg, bg, EstiloNenhum)

	saida := buf.Renderizar()
	linhas := strings.Split(saida, "\n")
	if len(linhas) != 2 {
		t.Fatalf("esperadas 2 linhas, obtidas %d", len(linhas))
	}

	for i, linha := range linhas {
		if !strings.HasSuffix(linha, "\x1b[0m") {
			t.Fatalf("linha %d deveria terminar com reset SGR \\x1b[0m", i)
		}
		// Compressao intra-frame: 10 celulas identicas devem emitir FG e BG apenas 1 vez na linha.
		if cnt := strings.Count(linha, "\x1b[38;2;100;150;200m"); cnt != 1 {
			t.Fatalf("linha %d deveria emitir FG SGR exatamente 1 vez (compressao), obtido %d", i, cnt)
		}
		if cnt := strings.Count(linha, "\x1b[48;2;10;20;30m"); cnt != 1 {
			t.Fatalf("linha %d deveria emitir BG SGR exatamente 1 vez (compressao), obtido %d", i, cnt)
		}
	}
}

func TestCompositorFrameSemEmojisEComJogador(t *testing.T) {
	motor := jogo.NovaRun(jogo.ConfigRun{Seed: 42})
	comp := NovoCompositor(80, 24)

	frame := comp.ComporFrame(motor, 80, 24, 30, 0)
	linhas := strings.Split(frame, "\n")
	if len(linhas) != 24 {
		t.Fatalf("esperadas 24 linhas no frame, obtidas %d", len(linhas))
	}

	if !strings.Contains(frame, "@") {
		t.Fatalf("frame deveria conter o glifo do jogador '@'")
	}

	for _, r := range frame {
		// Rejeitar faixas comuns de emojis (Miscellaneous Symbols / Dingbats / Emoticons / Supplemental Symbols).
		if (r >= 0x1F300 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x26FF) || (r >= 0x2700 && r <= 0x27BF) {
			t.Fatalf("emoji detectado no grid do compositor: U+%04X", r)
		}
	}
}
