package cards

import (
	"strings"
	"testing"
)

func TestExtractLocalizedFromYamlYugi_StandardCard(t *testing.T) {
	yc := yamlYugiCard{
		Password: 4031928,
		Name: map[string]string{
			"pt": "Mudança de Opinião",
			"es": "Cambio de Fidelidad",
		},
		Text: map[string]string{
			"pt": "Escolha 1 monstro que seu oponente controla; tome o controle dele até a Fase Final.",
			"es": "Selecciona 1 monstruo que controle tu adversario; toma su control hasta la End Phase.",
		},
	}

	nPT, dPT, nES, dES := extractLocalizedFromYamlYugi(yc)
	if nPT != "Mudança de Opinião" {
		t.Fatalf("expected PT name Mudança de Opinião, got %q", nPT)
	}
	if nES != "Cambio de Fidelidad" {
		t.Fatalf("expected ES name Cambio de Fidelidad, got %q", nES)
	}
	if !strings.Contains(dPT, "tome o controle dele") {
		t.Fatalf("unexpected PT desc: %q", dPT)
	}
	if !strings.Contains(dES, "toma su control") {
		t.Fatalf("unexpected ES desc: %q", dES)
	}
}

func TestExtractLocalizedFromYamlYugi_PendulumCard(t *testing.T) {
	yc := yamlYugiCard{
		Password: 16178681,
		Name: map[string]string{
			"pt": "Dragão Pêndulo de Olhos Anômalos",
			"es": "Dragón de Péndulo de Ojos Anómalos",
		},
		PendulumEffect: map[string]string{
			"pt": "Você pode reduzir a 0 o dano de batalha que sofrer.",
			"es": "Puedes reducir a 0 el daño de batalla que recibas.",
		},
		Text: map[string]string{
			"pt": "Se este card batalhar um monstro do oponente, dobre o dano de batalha.",
			"es": "Si esta carta batalla con un monstruo del adversario, duplica el daño de batalla.",
		},
	}

	_, dPT, _, dES := extractLocalizedFromYamlYugi(yc)
	if !strings.HasPrefix(dPT, "[ Efeito de Pêndulo ]") || !strings.Contains(dPT, "dobre o dano de batalha") {
		t.Fatalf("expected combined PT pendulum + monster text, got %q", dPT)
	}
	if !strings.HasPrefix(dES, "[ Efecto de Péndulo ]") || !strings.Contains(dES, "duplica el daño de batalla") {
		t.Fatalf("expected combined ES pendulum + monster text, got %q", dES)
	}
}
