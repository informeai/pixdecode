package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/informeai/pixdecode/internal/dinamico"
	"github.com/informeai/pixdecode/internal/pix"
)

const uso = `pixdecode — decodifica um código PIX copia-e-cola no terminal

Uso:
  pixdecode "<codigo copia e cola>"
  echo "<codigo>" | pixdecode
  pixdecode -json "<codigo>"

Flags:
  -json      saída em JSON
  -dinamico  se for PIX dinâmico, busca a cobrança na URL do payload
`

func main() {
	jsonOut := flag.Bool("json", false, "saída em JSON")
	buscarDinamico := flag.Bool("dinamico", false, "busca a cobrança se for PIX dinâmico")
	flag.Usage = func() { fmt.Fprint(os.Stderr, uso) }
	flag.Parse()

	brcode, err := lerEntrada(flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(2)
	}

	p, err := pix.Decode(brcode)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(p)
	} else {
		imprimir(p)
	}

	if *buscarDinamico && p.URL != "" {
		cobranca, err := dinamico.Buscar(context.Background(), p.URL)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro buscando cobrança:", err)
			os.Exit(1)
		}
		fmt.Println("\nCobrança dinâmica:")
		b, _ := json.MarshalIndent(cobranca, "", "  ")
		fmt.Println(string(b))
	}
}

func lerEntrada(args []string) (string, error) {
	if len(args) > 0 {
		return strings.Join(args, ""), nil
	}
	fi, _ := os.Stdin.Stat()
	if fi.Mode()&os.ModeCharDevice != 0 {
		return "", fmt.Errorf("nenhum código informado\n\n%s", uso)
	}
	b, err := io.ReadAll(bufio.NewReader(os.Stdin))
	return strings.TrimSpace(string(b)), err
}

func linha(rotulo, valor string) {
	if valor != "" {
		fmt.Printf("  %-12s %s\n", rotulo, valor)
	}
}

func imprimir(p *pix.Payload) {
	tipo := "estático"
	if p.Dinamico {
		tipo = "dinâmico"
	}
	fmt.Printf("$ pixdecode — BR Code %s\n\n", tipo)
	linha("Recebedor", p.Recebedor)
	linha("Cidade", p.Cidade)
	linha("Chave", p.Chave)
	linha("Valor", p.ValorFormatado())
	linha("Descrição", p.Descricao)
	linha("TxID", p.TxID)
	linha("URL", p.URL)
	linha("Moeda", moeda(p.Moeda))
	linha("País", p.Pais)
	if p.CRCInformado != "" {
		status := "válido ✓"
		if !p.CRCValido {
			status = "INVÁLIDO ✗"
		}
		linha("CRC16", p.CRCInformado+" ("+status+")")
	}
}

func moeda(codigo string) string {
	if codigo == "986" {
		return "BRL (986)"
	}
	return codigo
}
