package pix

import "testing"

const exemplo = "00020101021126680014br.gov.bcb.pix0127contato.informeai@gmail.com0215teste pixdecode520400005303986540510.505802BR5918WELLINGTON GADELHA6007MOSSORO62110507TX123456304BC35"

func TestDecodeEstatico(t *testing.T) {
	p, err := Decode(exemplo)
	if err != nil {
		t.Fatal(err)
	}
	if p.Chave != "contato.informeai@gmail.com" {
		t.Errorf("chave = %q", p.Chave)
	}
	if p.Recebedor != "WELLINGTON GADELHA" || p.Cidade != "MOSSORO" {
		t.Errorf("recebedor/cidade = %q/%q", p.Recebedor, p.Cidade)
	}
	if p.ValorFormatado() != "R$ 10,50" {
		t.Errorf("valor = %q", p.ValorFormatado())
	}
	if p.TxID != "TX12345" {
		t.Errorf("txid = %q", p.TxID)
	}
	if !p.CRCValido {
		t.Error("CRC deveria ser válido")
	}
	if p.Dinamico {
		t.Error("payload estático marcado como dinâmico")
	}
}

func TestCRCInvalido(t *testing.T) {
	adulterado := exemplo[:len(exemplo)-4] + "0000"
	p, err := Decode(adulterado)
	if err != nil {
		t.Fatal(err)
	}
	if p.CRCValido {
		t.Error("CRC adulterado marcado como válido")
	}
}

func TestPayloadInvalido(t *testing.T) {
	for _, s := range []string{"", "abc", "0002010102"} {
		if _, err := Decode(s); err == nil {
			t.Errorf("Decode(%q) deveria falhar", s)
		}
	}
}
