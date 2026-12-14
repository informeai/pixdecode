// Package dinamico busca e decodifica a cobrança de um PIX dinâmico.
//
// No PIX dinâmico, o BR Code traz só uma URL (campo 26/25). Um GET nessa
// URL retorna um JWT (JWS) cujas claims trazem os dados da cobrança:
// valor, chave, txid, calendário de expiração, devedor e recebedor.
//
// A assinatura do JWT é do PSP recebedor; aqui apenas decodificamos as
// claims para exibição — não validamos a assinatura nem pagamos nada.
package dinamico

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Cobranca são as claims relevantes do JWT da cobrança dinâmica.
type Cobranca struct {
	TxID               string          `json:"txid,omitempty"`
	Chave              string          `json:"chave,omitempty"`
	SolicitacaoPagador string          `json:"solicitacaoPagador,omitempty"`
	Valor              json.RawMessage `json:"valor,omitempty"`
	Calendario         json.RawMessage `json:"calendario,omitempty"`
	Devedor            json.RawMessage `json:"devedor,omitempty"`
	Recebedor          json.RawMessage `json:"recebedor,omitempty"`
	Status             string          `json:"status,omitempty"`
	Revisao            *int            `json:"revisao,omitempty"`
	// Claims completas, para quem quiser inspecionar tudo.
	Claims map[string]json.RawMessage `json:"claims,omitempty"`
}

// Buscar faz GET na URL da cobrança e decodifica o JWT retornado.
func Buscar(ctx context.Context, rawURL string) (*Cobranca, error) {
	u, err := validarURL(rawURL)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/jose, text/plain, */*")
	req.Header.Set("User-Agent", "pixdecode/1.0 (+https://informeai.com.br/pixdecode)")

	cliente := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("redirecionamentos demais")
			}
			_, err := validarURL(req.URL.String())
			return err
		},
	}
	resp, err := cliente.Do(req)
	if err != nil {
		return nil, fmt.Errorf("buscando cobrança: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PSP respondeu %s", resp.Status)
	}
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return nil, err
	}
	return DecodificarJWT(strings.TrimSpace(string(corpo)))
}

// DecodificarJWT extrai as claims de um JWS compacto (header.payload.assinatura).
func DecodificarJWT(token string) (*Cobranca, error) {
	partes := strings.Split(token, ".")
	if len(partes) != 3 {
		return nil, errors.New("resposta do PSP não é um JWT")
	}
	payload, err := base64.RawURLEncoding.DecodeString(partes[1])
	if err != nil {
		// Alguns PSPs usam base64url com padding.
		payload, err = base64.URLEncoding.DecodeString(partes[1])
		if err != nil {
			return nil, fmt.Errorf("payload do JWT inválido: %w", err)
		}
	}
	var claims map[string]json.RawMessage
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("claims do JWT inválidas: %w", err)
	}

	c := &Cobranca{Claims: claims}
	_ = json.Unmarshal(claims["txid"], &c.TxID)
	_ = json.Unmarshal(claims["chave"], &c.Chave)
	_ = json.Unmarshal(claims["solicitacaoPagador"], &c.SolicitacaoPagador)
	_ = json.Unmarshal(claims["status"], &c.Status)
	if v, ok := claims["revisao"]; ok {
		var r int
		if json.Unmarshal(v, &r) == nil {
			c.Revisao = &r
		}
	}
	c.Valor = claims["valor"]
	c.Calendario = claims["calendario"]
	c.Devedor = claims["devedor"]
	c.Recebedor = claims["recebedor"]
	return c, nil
}

// validarURL aceita só HTTPS público — proteção básica contra SSRF,
// já que a URL vem do payload colado pelo usuário.
func validarURL(raw string) (*url.URL, error) {
	if strings.Contains(raw, "://") && !strings.HasPrefix(raw, "https://") {
		return nil, errors.New("URL da cobrança precisa ser HTTPS")
	}
	if !strings.HasPrefix(raw, "https://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, errors.New("URL da cobrança inválida")
	}
	if u.Scheme != "https" {
		return nil, errors.New("URL da cobrança precisa ser HTTPS")
	}
	host := u.Hostname()
	if ip := net.ParseIP(host); ip != nil {
		if !ipPublico(ip) {
			return nil, errors.New("URL aponta para endereço não público")
		}
		return u, nil
	}
	ips, err := net.DefaultResolver.LookupIP(context.Background(), "ip", host)
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("não resolveu %s", host)
	}
	for _, ip := range ips {
		if !ipPublico(ip) {
			return nil, errors.New("URL resolve para endereço não público")
		}
	}
	return u, nil
}

func ipPublico(ip net.IP) bool {
	return !(ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast())
}
