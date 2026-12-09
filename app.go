package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Config struct {
	Servico string
	Versao  string
}

type App struct {
	cfg     Config
	log     *slog.Logger
	pronto  atomic.Bool
	inicio  time.Time
	mu      sync.Mutex
	total   map[string]uint64 // "rota|codigo" -> requisições
	duracao map[string]float64
	qtd     map[string]uint64
}

func NewApp(cfg Config, log *slog.Logger) *App {
	a := &App{
		cfg:     cfg,
		log:     log,
		inicio:  time.Now(),
		total:   map[string]uint64{},
		duracao: map[string]float64{},
		qtd:     map[string]uint64{},
	}
	a.pronto.Store(true)
	return a
}

func (a *App) SetPronto(v bool) { a.pronto.Store(v) }

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.raiz)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		escreveJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !a.pronto.Load() {
			escreveJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "desligando"})
			return
		}
		escreveJSON(w, http.StatusOK, map[string]string{"status": "pronto"})
	})
	mux.HandleFunc("GET /metrics", a.metricas)
	return a.observa(mux)
}

func (a *App) raiz(w http.ResponseWriter, _ *http.Request) {
	host, _ := os.Hostname()
	escreveJSON(w, http.StatusOK, map[string]string{
		"servico":  a.cfg.Servico,
		"versao":   a.cfg.Versao,
		"pod":      host,
		"mensagem": "Olá! Este serviço nasceu no portal e chegou ao ar por GitOps.",
	})
}

// semLog lista as rotas chamadas pelo cluster (sondas e raspagem do
// Prometheus): elas entram nas métricas, mas não no log.
var semLog = map[string]bool{"/healthz": true, "/readyz": true, "/metrics": true}

// observa mede cada requisição e escreve uma linha de log em JSON.
func (a *App) observa(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		rec := &gravador{ResponseWriter: w, codigo: http.StatusOK}
		next.ServeHTTP(rec, r)
		d := time.Since(inicio)

		rota := r.Pattern
		if rota == "" {
			rota = "desconhecida"
		}
		rota = strings.TrimSuffix(strings.TrimPrefix(rota, "GET "), "{$}")
		chave := fmt.Sprintf("%s|%d", rota, rec.codigo)
		a.mu.Lock()
		a.total[chave]++
		a.duracao[rota] += d.Seconds()
		a.qtd[rota]++
		a.mu.Unlock()

		if !semLog[r.URL.Path] {
			a.log.Info("requisicao", "metodo", r.Method, "caminho", r.URL.Path,
				"codigo", rec.codigo, "duracao_ms", d.Milliseconds())
		}
	})
}

func (a *App) metricas(w http.ResponseWriter, _ *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var b strings.Builder
	b.WriteString("# HELP http_requests_total Requisições atendidas.\n# TYPE http_requests_total counter\n")
	for _, k := range ordenadas(a.total) {
		p := strings.SplitN(k, "|", 2)
		fmt.Fprintf(&b, "http_requests_total{rota=%q,codigo=%q} %d\n", p[0], p[1], a.total[k])
	}
	b.WriteString("# HELP http_request_duration_seconds Tempo das requisições.\n# TYPE http_request_duration_seconds summary\n")
	for _, r := range ordenadas(a.qtd) {
		fmt.Fprintf(&b, "http_request_duration_seconds_sum{rota=%q} %g\n", r, a.duracao[r])
		fmt.Fprintf(&b, "http_request_duration_seconds_count{rota=%q} %d\n", r, a.qtd[r])
	}
	b.WriteString("# HELP processo_iniciado_em_segundos Hora em que o processo subiu (epoch).\n# TYPE processo_iniciado_em_segundos gauge\n")
	fmt.Fprintf(&b, "processo_iniciado_em_segundos %d\n", a.inicio.Unix())
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = w.Write([]byte(b.String()))
}

func ordenadas[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

type gravador struct {
	http.ResponseWriter
	codigo int
}

func (g *gravador) WriteHeader(c int) {
	g.codigo = c
	g.ResponseWriter.WriteHeader(c)
}

func escreveJSON(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(v)
}
