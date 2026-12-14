package dinamico

import (
	"encoding/base64"
	"testing"
)

func jwt(payload string) string {
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"RS256"}`)) + "." + enc([]byte(payload)) + "." + enc([]byte("assinatura"))
}

func TestDecodificarJWT(t *testing.T) {
	token := jwt(`{"txid":"abc123","chave":"contato.informeai@gmail.com","valor":{"original":"25.00"},"calendario":{"criacao":"2026-12-14T10:00:00Z","expiracao":3600},"solicitacaoPagador":"teste","status":"ATIVA","revisao":0}`)
	c, err := DecodificarJWT(token)
	if err != nil {
		t.Fatal(err)
	}
	if c.TxID != "abc123" || c.Chave != "contato.informeai@gmail.com" || c.Status != "ATIVA" {
		t.Errorf("claims inesperadas: %+v", c)
	}
	if string(c.Valor) != `{"original":"25.00"}` {
		t.Errorf("valor = %s", c.Valor)
	}
}

func TestJWTInvalido(t *testing.T) {
	for _, s := range []string{"", "abc", "a.b", "a.!!!.c"} {
		if _, err := DecodificarJWT(s); err == nil {
			t.Errorf("DecodificarJWT(%q) deveria falhar", s)
		}
	}
}

func TestValidarURLBloqueiaPrivado(t *testing.T) {
	for _, s := range []string{"https://127.0.0.1/cob", "https://192.168.0.1/cob", "http://exemplo.com/cob"} {
		if _, err := validarURL(s); err == nil {
			t.Errorf("validarURL(%q) deveria falhar", s)
		}
	}
}
