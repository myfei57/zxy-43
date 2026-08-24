package console

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"substation/internal/alarm"
	"substation/internal/audit"
	"substation/internal/device"
	"substation/internal/door"
	"substation/internal/env"
	"substation/internal/ns"
	"substation/internal/patrol"
	"substation/internal/quota"
	"substation/internal/rule"
	"substation/internal/sensor"
	"substation/internal/sfd"
	"substation/internal/store"
)

// Server wires every domain service behind the console router.
type Server struct {
	root      *store.Root
	clk       sensor.Clock
	ns        *ns.Registry
	devices   *device.Service
	sensors   *sensor.Service
	env       *env.Service
	rules     *rule.Service
	sfd       *sfd.Service
	doors     *door.Service
	alarms    *alarm.Service
	patrols   *patrol.Service
	quotas    *quota.Service
	audits    *audit.Service
	collector *device.Collector
}

// New assembles the console server.
func New(root *store.Root, clk sensor.Clock, nsReg *ns.Registry, devices *device.Service, sensors *sensor.Service,
	envSvc *env.Service, rules *rule.Service, sfdSvc *sfd.Service, doors *door.Service, alarms *alarm.Service,
	patrols *patrol.Service, quotas *quota.Service, audits *audit.Service, collector *device.Collector) *Server {
	return &Server{
		root:      root,
		clk:       clk,
		ns:        nsReg,
		devices:   devices,
		sensors:   sensors,
		env:       envSvc,
		rules:     rules,
		sfd:       sfdSvc,
		doors:     doors,
		alarms:    alarms,
		patrols:   patrols,
		quotas:    quotas,
		audits:    audits,
		collector: collector,
	}
}

func (s *Server) handleOverview(w http.ResponseWriter, req *http.Request) {
	devices, _ := s.devices.List("")
	sensors, _ := s.sensors.List("")
	alarms, _ := s.alarms.List("")
	online, _ := s.sensors.OnlineSensors("")
	seq, _ := store.CurrentSequence(s.root, "sequence")
	writeJSON(w, http.StatusOK, map[string]any{
		"stations":       len(mustStations(s.ns)),
		"intervals":      len(mustIntervals(s.ns)),
		"devices":        len(devices),
		"sensors":        len(sensors),
		"online_sensors": len(online),
		"alarms":         len(alarms),
		"sequence":       seq,
		"time":           s.clk.Now(),
	})
}

func mustStations(r *ns.Registry) []ns.Station {
	out, _ := r.ListStations()
	return out
}

func mustIntervals(r *ns.Registry) []ns.Interval {
	out, _ := r.ListIntervals()
	return out
}

func (s *Server) handleListStations(w http.ResponseWriter, req *http.Request) {
	out, err := s.ns.ListStations()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateStation(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Name string `json:"name"`
		Area string `json:"area"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	st, err := s.ns.RegisterStation(body.Name, body.Area)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, st)
}

func (s *Server) handleListIntervals(w http.ResponseWriter, req *http.Request) {
	out, err := s.ns.ListIntervals()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleLookupInterval(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	station, interval, err := s.ns.Lookup(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"station": station, "interval": interval})
}

func (s *Server) handleCreateInterval(w http.ResponseWriter, req *http.Request) {
	var body struct {
		StationID string `json:"station_id"`
		Code      string `json:"code"`
		Name      string `json:"name"`
		Zone      string `json:"zone"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	iv, err := s.ns.RegisterInterval(body.StationID, body.Code, body.Name, body.Zone)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, iv)
}

func (s *Server) handleListDevices(w http.ResponseWriter, req *http.Request) {
	out, err := s.devices.List(req.URL.Query().Get("interval"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateDevice(w http.ResponseWriter, req *http.Request) {
	var body struct {
		StationID   string `json:"station_id"`
		IntervalID  string `json:"interval_id"`
		Kind        string `json:"kind"`
		Name        string `json:"name"`
		BoundSensor string `json:"bound_sensor"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	d, err := s.devices.Register(body.StationID, body.IntervalID, device.DeviceKind(body.Kind), body.Name, body.BoundSensor)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.audits.Record("device.register", d.ID, d.Name, true)
	writeJSON(w, http.StatusCreated, d)
}

func (s *Server) handleSetDeviceState(w http.ResponseWriter, req *http.Request) {
	var body struct {
		State string `json:"state"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	id := chi.URLParam(req, "id")
	if err := s.devices.SetState(id, device.DeviceState(body.State)); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "state": body.State})
}

func (s *Server) handleControlDevice(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Action string `json:"action"`
		Note   string `json:"note"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	id := chi.URLParam(req, "id")
	if err := s.devices.Execute(id, device.Action(body.Action), body.Note); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	_, _ = s.audits.Record("device.control", id, body.Action, true)
	seq, _ := s.devices.LastCommandSeq(id)
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "action": body.Action, "seq": seq})
}

func (s *Server) handleDeviceCommands(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	out, err := s.devices.Commands(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleListSensors(w http.ResponseWriter, req *http.Request) {
	out, err := s.sensors.List(req.URL.Query().Get("interval"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateSensor(w http.ResponseWriter, req *http.Request) {
	var body struct {
		IntervalID string `json:"interval_id"`
		Kind       string `json:"kind"`
		Name       string `json:"name"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	sen, err := s.sensors.Register(body.IntervalID, sensor.SensorKind(body.Kind), body.Name)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, sen)
}

func (s *Server) handleRestartSensor(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	sess, err := s.sensors.Restart(id)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	_, _ = s.audits.Record("sensor.restart", id, "session "+sess.ID, true)
	writeJSON(w, http.StatusOK, sess)
}

func (s *Server) handleSensorState(w http.ResponseWriter, req *http.Request) {
	var body struct {
		State string `json:"state"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	id := chi.URLParam(req, "id")
	if err := s.sensors.SetState(id, sensor.SensorState(body.State)); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "state": body.State})
}

func (s *Server) handleSensorSessions(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	out, err := s.sensors.Sessions().ListSessions(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleSensorReadings(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	out, err := s.sensors.Readings(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCollectSensor(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Value float64 `json:"value"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	id := chi.URLParam(req, "id")
	r, err := s.collector.Collect(id, body.Value)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, r)
}

func (s *Server) handleSample(w http.ResponseWriter, req *http.Request) {
	var body struct {
		SensorID string  `json:"sensor_id"`
		Value    float64 `json:"value"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	sen, err := s.sensors.Get(body.SensorID)
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	if err := s.quotas.Check(sen.IntervalID); err != nil {
		writeErr(w, http.StatusTooManyRequests, err.Error())
		return
	}
	r, err := s.sensors.Sample(body.SensorID, body.Value)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	verdict, err := s.env.Ingest(r)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	fired, _ := s.rules.Evaluate(r)
	_ = s.quotas.Consume(sen.IntervalID)
	writeJSON(w, http.StatusOK, map[string]any{
		"reading": r,
		"verdict": verdict,
		"fired":   fired,
	})
}

func (s *Server) handleEnvWindows(w http.ResponseWriter, req *http.Request) {
	out, err := s.env.Windows(req.URL.Query().Get("interval"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleEnvReadings(w http.ResponseWriter, req *http.Request) {
	out, err := s.env.Samples(req.URL.Query().Get("interval"), req.URL.Query().Get("window"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleSetThreshold(w http.ResponseWriter, req *http.Request) {
	var body struct {
		IntervalID string  `json:"interval_id"`
		High       float64 `json:"high"`
		Deadband   float64 `json:"deadband"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	if err := s.env.SetThreshold(body.IntervalID, body.High, body.Deadband); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, body)
}

func (s *Server) handleListRules(w http.ResponseWriter, req *http.Request) {
	out, err := s.rules.List()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateRule(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Name    string            `json:"name"`
		Trigger string            `json:"trigger"`
		Actions []rule.RuleAction `json:"actions"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	r, err := s.rules.Create(body.Name, body.Trigger, body.Actions)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, r)
}

func (s *Server) handleUpdateRule(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Actions []rule.RuleAction `json:"actions"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	id := chi.URLParam(req, "id")
	r, err := s.rules.Update(id, body.Actions)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, r)
}

func (s *Server) handleActivateRule(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Version    int    `json:"version"`
		PayloadSHA string `json:"payload_sha"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	id := chi.URLParam(req, "id")
	if err := s.rules.Activate(id, body.Version, body.PayloadSHA); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	_, _ = s.audits.Record("rule.activate", id, "version "+itoa(body.Version), true)
	durable, _ := store.CurrentRuleVersion(s.root, id)
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "durable_version": durable})
}

func (s *Server) handleFireRule(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	results, err := s.rules.Fire(id)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func (s *Server) handleRestoreRule(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	results, err := s.rules.Restore(id)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func (s *Server) handleSfdList(w http.ResponseWriter, req *http.Request) {
	out, err := s.sfd.List()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleSfdConfig(w http.ResponseWriter, req *http.Request) {
	var body struct {
		IntervalID   string  `json:"interval_id"`
		Limit        float64 `json:"limit"`
		RecoveryBand float64 `json:"recovery_band"`
		FanDeviceID  string  `json:"fan_device_id"`
		DoorID       string  `json:"door_id"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	if err := s.sfd.Configure(body.IntervalID, body.Limit, body.RecoveryBand, body.FanDeviceID, body.DoorID); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, body)
}

func (s *Server) handleSfdReading(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Concentration float64 `json:"concentration"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	interval := chi.URLParam(req, "interval")
	st, err := s.sfd.Evaluate(interval, body.Concentration)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleListDoors(w http.ResponseWriter, req *http.Request) {
	out, err := s.doors.List()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateDoor(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Name       string `json:"name"`
		IntervalID string `json:"interval_id"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	d, err := s.doors.Register(body.Name, body.IntervalID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (s *Server) handleDoorRequest(w http.ResponseWriter, req *http.Request) {
	var body struct {
		SubjectID string `json:"subject_id"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	id := chi.URLParam(req, "id")
	decision, err := s.doors.Request(id, body.SubjectID)
	if err != nil && !errors.Is(err, door.ErrAccessDenied) {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, decision)
}

func (s *Server) handleDoorUnlock(w http.ResponseWriter, req *http.Request) {
	var body struct {
		SubjectID string `json:"subject_id"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	id := chi.URLParam(req, "id")
	decision, err := s.doors.Unlock(id, body.SubjectID)
	if err != nil {
		writeErr(w, http.StatusForbidden, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, decision)
}

func (s *Server) handleCreateGrant(w http.ResponseWriter, req *http.Request) {
	var body struct {
		DoorID     string    `json:"door_id"`
		SubjectID  string    `json:"subject_id"`
		Kind       string    `json:"kind"`
		Priority   int       `json:"priority"`
		ValidFrom  time.Time `json:"valid_from"`
		ValidUntil time.Time `json:"valid_until"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	g := store.DoorGrant{
		ID:         uuid.NewString(),
		DoorID:     body.DoorID,
		SubjectID:  body.SubjectID,
		Kind:       store.GrantKind(body.Kind),
		Priority:   body.Priority,
		ValidFrom:  body.ValidFrom,
		ValidUntil: body.ValidUntil,
		Active:     true,
	}
	if err := store.SaveGrant(s.root, g); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (s *Server) handleListGrants(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	out, err := store.ListGrants(s.root, id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleListAllGrants(w http.ResponseWriter, req *http.Request) {
	out, err := store.LoadGrants(s.root)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleDoorAlarms(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	out, err := s.doors.AlarmRecords(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleDoorAccess(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	out, err := s.doors.AccessRecords(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleListAlarms(w http.ResponseWriter, req *http.Request) {
	out, err := s.alarms.List(req.URL.Query().Get("interval"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleConfirmAlarm(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	if err := s.alarms.Confirm(id); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "state": "confirmed"})
}

func (s *Server) handleEscalateAlarm(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	escalated, err := s.alarms.Escalate(id)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "escalated": escalated})
}

func (s *Server) handleListPatrols(w http.ResponseWriter, req *http.Request) {
	rounds, err := s.patrols.Patrols()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	records, err := s.patrols.List(req.URL.Query().Get("interval"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"patrols": rounds, "records": records})
}

func (s *Server) handleStartPatrol(w http.ResponseWriter, req *http.Request) {
	var body struct {
		IntervalID string `json:"interval_id"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	p, err := s.patrols.Start(body.IntervalID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleEndPatrol(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Results []patrol.Result `json:"results"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	id := chi.URLParam(req, "id")
	p, err := s.patrols.End(id, body.Results)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleReplayPatrol(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	out, err := s.patrols.Replay(id)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleQuotaStatus(w http.ResponseWriter, req *http.Request) {
	interval := req.URL.Query().Get("interval")
	if interval == "" {
		writeErr(w, http.StatusBadRequest, "interval required")
		return
	}
	u, err := s.quotas.Usage(interval)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleConfigureQuota(w http.ResponseWriter, req *http.Request) {
	var body struct {
		IntervalID string `json:"interval_id"`
		MaxSamples int    `json:"max_samples"`
	}
	if !parseBody(w, req, &body) {
		return
	}
	if err := s.quotas.Configure(body.IntervalID, body.MaxSamples); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, body)
}

func (s *Server) handleAudit(w http.ResponseWriter, req *http.Request) {
	out, err := s.audits.List(queryInt(req, "limit", 200))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}
