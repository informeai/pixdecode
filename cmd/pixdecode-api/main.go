// pixdecode-api: back-end do pixdecode para PIX dinâmico.
//
//	GET /healthz
//	GET /api/pix/dinamico?url=<url-da-cobranca>
//	GET /api/pix/dinamico?brcode=<copia-e-cola>
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/informeai/pixdecode/internal/dinamico"
	"github.com/informeai/pixdecode/internal/pix"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8081"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","servico":"pixdecode-api"}`))
	})
	mux.HandleFunc("/api/pix/dinamico", dinamicoHandler)

	srv := &http.Server{
		Addr:         ":" + porta,
		Handler:      logRequisicoes(cors(mux)),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 20 * time.Second,
	}
	log.Printf("pixdecode-api ouvindo em :%s", porta)
	log.Fatal(srv.ListenAndServe())
}

func dinamicoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		erro(w, http.StatusMethodNotAllowed, "use GET")
		return
	}
	urlCobranca := r.URL.Query().Get("url")
	if brcode := r.URL.Query().Get("brcode"); brcode != "" {
		p, err := pix.Decode(brcode)
		if err != nil {
			erro(w, http.StatusBadRequest, "brcode inválido: "+err.Error())
			return
		}
		if p.URL == "" {
			erro(w, http.StatusBadRequest, "esse PIX não é dinâmico (sem URL de cobrança)")
			return
		}
		urlCobranca = p.URL
	}
	if urlCobranca == "" {
		erro(w, http.StatusBadRequest, "informe ?url= ou ?brcode=")
		return
	}

	cobranca, err := dinamico.Buscar(r.Context(), urlCobranca)
	if err != nil {
		erro(w, http.StatusBadGateway, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(cobranca)
}

func erro(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"erro": msg})
}

// logRequisicoes registra método, rota, status e duração de cada chamada.
// A query string fica de fora de propósito: ela carrega o copia-e-cola.
func logRequisicoes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s %d %s %s", r.Method, r.URL.Path, rec.status,
			time.Since(inicio).Round(time.Millisecond), r.RemoteAddr)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// cors libera só o site do informeai (e localhost para desenvolvimento).
func cors(next http.Handler) http.Handler {
	permitidas := map[string]bool{
		"https://informeai.com.br":     true,
		"https://www.informeai.com.br": true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origem := r.Header.Get("Origin")
		if permitidas[origem] || strings.HasPrefix(origem, "http://localhost") {
			w.Header().Set("Access-Control-Allow-Origin", origem)
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
