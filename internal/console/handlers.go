package console

import "net/http"

func writeHTML(w http.ResponseWriter, content string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(content))
}

func (s *Server) handleIndex(w http.ResponseWriter, req *http.Request) {
	writeHTML(w, s.IndexPage())
}

func (s *Server) handleEnvPage(w http.ResponseWriter, req *http.Request) {
	writeHTML(w, s.EnvPage(req.URL.Query().Get("interval")))
}

func (s *Server) handleDevicesPage(w http.ResponseWriter, req *http.Request) {
	writeHTML(w, s.DevicesPage(req.URL.Query().Get("interval")))
}

func (s *Server) handleAlarmsPage(w http.ResponseWriter, req *http.Request) {
	writeHTML(w, s.AlarmsPage(req.URL.Query().Get("interval")))
}

func (s *Server) handlePatrolsPage(w http.ResponseWriter, req *http.Request) {
	writeHTML(w, s.PatrolsPage(req.URL.Query().Get("interval")))
}
