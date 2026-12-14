// Package pix decodifica payloads PIX (BR Code / EMV QRCPS-MPM).
package pix

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Payload é um BR Code decodificado.
type Payload struct {
	FormatIndicator   string `json:"format_indicator,omitempty"`   // 00
	PointOfInitiation string `json:"point_of_initiation,omitempty"` // 01: 11 estático, 12 dinâmico
	GUI               string `json:"gui,omitempty"`                 // 26/00
	Chave             string `json:"chave,omitempty"`               // 26/01
	Descricao         string `json:"descricao,omitempty"`           // 26/02
	URL               string `json:"url,omitempty"`                 // 26/25 (dinâmico)
	MCC               string `json:"mcc,omitempty"`                 // 52
	Moeda             string `json:"moeda,omitempty"`               // 53: 986 = BRL
	Valor             string `json:"valor,omitempty"`               // 54
	Pais              string `json:"pais,omitempty"`                // 58
	Recebedor         string `json:"recebedor,omitempty"`           // 59
	Cidade            string `json:"cidade,omitempty"`              // 60
	CEP               string `json:"cep,omitempty"`                 // 61
	TxID              string `json:"txid,omitempty"`                // 62/05
	CRCInformado      string `json:"crc_informado,omitempty"`       // 63
	CRCValido         bool   `json:"crc_valido"`
	Dinamico          bool   `json:"dinamico"`
}

// Dinamico retorna true se o payload é dinâmico (com URL de cobrança).
func (p *Payload) ehDinamico() bool {
	return p.PointOfInitiation == "12" || p.URL != ""
}

type campo struct {
	id, valor string
}

func parseTLV(s string) ([]campo, error) {
	var campos []campo
	for len(s) > 0 {
		if len(s) < 4 {
			return nil, fmt.Errorf("payload truncado perto de %q", s)
		}
		id := s[:2]
		tam, err := strconv.Atoi(s[2:4])
		if err != nil {
			return nil, fmt.Errorf("tamanho inválido no campo %s: %q", id, s[2:4])
		}
		s = s[4:]
		if len(s) < tam {
			return nil, fmt.Errorf("campo %s declara %d bytes, restam %d", id, tam, len(s))
		}
		campos = append(campos, campo{id, s[:tam]})
		s = s[tam:]
	}
	return campos, nil
}

// CRC16 calcula o CRC-16/CCITT-FALSE (polinômio 0x1021, init 0xFFFF),
// usado no campo 63 do BR Code.
func CRC16(s string) string {
	crc := uint16(0xFFFF)
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for j := 0; j < 8; j++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return fmt.Sprintf("%04X", crc)
}

// Decode interpreta um código PIX copia-e-cola.
func Decode(brcode string) (*Payload, error) {
	brcode = strings.TrimSpace(brcode)
	if brcode == "" {
		return nil, errors.New("payload vazio")
	}
	campos, err := parseTLV(brcode)
	if err != nil {
		return nil, err
	}

	p := &Payload{}
	for _, c := range campos {
		switch c.id {
		case "00":
			p.FormatIndicator = c.valor
		case "01":
			p.PointOfInitiation = c.valor
		case "26", "27": // Merchant Account Information (PIX)
			sub, err := parseTLV(c.valor)
			if err != nil {
				return nil, fmt.Errorf("campo %s: %w", c.id, err)
			}
			for _, s := range sub {
				switch s.id {
				case "00":
					p.GUI = s.valor
				case "01":
					p.Chave = s.valor
				case "02":
					p.Descricao = s.valor
				case "25":
					p.URL = s.valor
				}
			}
		case "52":
			p.MCC = c.valor
		case "53":
			p.Moeda = c.valor
		case "54":
			p.Valor = c.valor
		case "58":
			p.Pais = c.valor
		case "59":
			p.Recebedor = c.valor
		case "60":
			p.Cidade = c.valor
		case "61":
			p.CEP = c.valor
		case "62": // Additional Data Field
			sub, err := parseTLV(c.valor)
			if err != nil {
				return nil, fmt.Errorf("campo 62: %w", err)
			}
			for _, s := range sub {
				if s.id == "05" {
					p.TxID = s.valor
				}
			}
		case "63":
			p.CRCInformado = strings.ToUpper(c.valor)
		}
	}

	if p.GUI != "" && !strings.EqualFold(p.GUI, "br.gov.bcb.pix") {
		return p, fmt.Errorf("GUI inesperado %q (esperado br.gov.bcb.pix)", p.GUI)
	}

	// O CRC é calculado sobre todo o payload, incluindo "6304".
	if idx := strings.LastIndex(brcode, "6304"); idx >= 0 && p.CRCInformado != "" {
		p.CRCValido = CRC16(brcode[:idx+4]) == p.CRCInformado
	}
	p.Dinamico = p.ehDinamico()
	return p, nil
}

// ValorFormatado devolve o valor como "R$ 10,50", ou "" se ausente.
func (p *Payload) ValorFormatado() string {
	if p.Valor == "" {
		return ""
	}
	return "R$ " + strings.Replace(p.Valor, ".", ",", 1)
}
