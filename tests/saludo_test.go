package tests

import (
	"testing"

	"github.com/maneul0498-netizen/go-ci-lab/saludo"
)

func TestSaludar(t *testing.T) {
	result := saludo.Saludar("Mariela")
	if result != "Hola Mariela" {
		t.Errorf("Esperaba 'Hola Mariela', obtuve '%s'", result)
	}
}
