package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func novoServidor(t *testing.T) (*App, *httptest.Server) {
	t.Helper()
	app := NewApp(Config{Servico: "teste", Versao: "v0"}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	return app, srv
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	corpo, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(corpo)
}

func TestRaizDevolveServicoEVersao(t *testing.T) {
	_, srv := novoServidor(t)
	codigo, corpo := get(t, srv.URL+"/")
	if codigo != http.StatusOK {
		t.Fatalf("código %d, esperava 200", codigo)
	}
	var r map[string]string
	if err := json.Unmarshal([]byte(corpo), &r); err != nil {
		t.Fatal(err)
	}
	if r["servico"] != "teste" || r["versao"] != "v0" {
		t.Fatalf("resposta inesperada: %v", r)
	}
}

func TestReadyzViraIndisponivelAoDesligar(t *testing.T) {
	app, srv := novoServidor(t)
	if c, _ := get(t, srv.URL+"/readyz"); c != http.StatusOK {
		t.Fatalf("readyz %d, esperava 200", c)
	}
	app.SetPronto(false)
	if c, _ := get(t, srv.URL+"/readyz"); c != http.StatusServiceUnavailable {
		t.Fatalf("readyz %d, esperava 503", c)
	}
}

func TestMetricasContamAsRequisicoes(t *testing.T) {
	_, srv := novoServidor(t)
	get(t, srv.URL+"/")
	get(t, srv.URL+"/")
	_, corpo := get(t, srv.URL+"/metrics")
	if !strings.Contains(corpo, `http_requests_total{rota="/",codigo="200"} 2`) {
		t.Fatalf("métrica não encontrada:\n%s", corpo)
	}
}

func TestSondasEMetricasNaoVaoParaOLog(t *testing.T) {
	var log strings.Builder
	h := NewApp(Config{Servico: "teste", Versao: "v0"}, slog.New(slog.NewJSONHandler(&log, nil))).Handler()
	// Chama o handler direto, sem servidor: o log é escrito depois da
	// resposta, e assim não há corrida entre a escrita e a leitura.
	chama := func(rota string) {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, rota, nil))
	}

	for _, rota := range []string{"/healthz", "/readyz", "/metrics"} {
		chama(rota)
	}
	if log.Len() != 0 {
		t.Fatalf("esperava log vazio, veio:\n%s", log.String())
	}
	chama("/")
	if !strings.Contains(log.String(), `"caminho":"/"`) {
		t.Fatalf("a rota / devia ir para o log, veio:\n%s", log.String())
	}
}

func TestRotaDesconhecidaDa404(t *testing.T) {
	_, srv := novoServidor(t)
	if c, _ := get(t, srv.URL+"/nao-existe"); c != http.StatusNotFound {
		t.Fatalf("código %d, esperava 404", c)
	}
}
