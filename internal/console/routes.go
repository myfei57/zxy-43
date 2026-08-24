package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// NewRouter wires every console page and API route.
func (s *Server) NewRouter() http.Handler {
	r := chi.NewRouter()
	r.Get("/", s.handleIndex)
	r.Get("/env", s.handleEnvPage)
	r.Get("/devices", s.handleDevicesPage)
	r.Get("/alarms", s.handleAlarmsPage)
	r.Get("/patrols", s.handlePatrolsPage)

	r.Get("/api/overview", s.handleOverview)
	r.Get("/api/stations", s.handleListStations)
	r.Post("/api/stations", s.handleCreateStation)
	r.Get("/api/intervals", s.handleListIntervals)
	r.Post("/api/intervals", s.handleCreateInterval)
	r.Get("/api/intervals/{id}", s.handleLookupInterval)

	r.Get("/api/devices", s.handleListDevices)
	r.Post("/api/devices", s.handleCreateDevice)
	r.Post("/api/devices/{id}/state", s.handleSetDeviceState)
	r.Post("/api/devices/{id}/control", s.handleControlDevice)
	r.Get("/api/devices/{id}/commands", s.handleDeviceCommands)

	r.Get("/api/sensors", s.handleListSensors)
	r.Post("/api/sensors", s.handleCreateSensor)
	r.Post("/api/sensors/{id}/restart", s.handleRestartSensor)
	r.Post("/api/sensors/{id}/state", s.handleSensorState)
	r.Get("/api/sensors/{id}/sessions", s.handleSensorSessions)
	r.Get("/api/sensors/{id}/readings", s.handleSensorReadings)
	r.Post("/api/sensors/{id}/collect", s.handleCollectSensor)
	r.Post("/api/sample", s.handleSample)

	r.Get("/api/env/windows", s.handleEnvWindows)
	r.Get("/api/env/readings", s.handleEnvReadings)
	r.Post("/api/env/threshold", s.handleSetThreshold)

	r.Get("/api/rules", s.handleListRules)
	r.Post("/api/rules", s.handleCreateRule)
	r.Post("/api/rules/{id}/actions", s.handleUpdateRule)
	r.Post("/api/rules/{id}/activate", s.handleActivateRule)
	r.Post("/api/rules/{id}/fire", s.handleFireRule)
	r.Post("/api/rules/{id}/restore", s.handleRestoreRule)

	r.Get("/api/sfd", s.handleSfdList)
	r.Post("/api/sfd/config", s.handleSfdConfig)
	r.Post("/api/sfd/{interval}/reading", s.handleSfdReading)

	r.Get("/api/doors", s.handleListDoors)
	r.Get("/api/grants", s.handleListAllGrants)
	r.Post("/api/doors", s.handleCreateDoor)
	r.Post("/api/doors/{id}/request", s.handleDoorRequest)
	r.Post("/api/doors/{id}/unlock", s.handleDoorUnlock)
	r.Post("/api/doors/{id}/grants", s.handleCreateGrant)
	r.Get("/api/doors/{id}/grants", s.handleListGrants)
	r.Get("/api/doors/{id}/alarms", s.handleDoorAlarms)
	r.Get("/api/doors/{id}/access", s.handleDoorAccess)

	r.Get("/api/alarms", s.handleListAlarms)
	r.Post("/api/alarms/{id}/confirm", s.handleConfirmAlarm)
	r.Post("/api/alarms/{id}/escalate", s.handleEscalateAlarm)

	r.Get("/api/patrols", s.handleListPatrols)
	r.Post("/api/patrols", s.handleStartPatrol)
	r.Post("/api/patrols/{id}/end", s.handleEndPatrol)
	r.Post("/api/patrols/{id}/replay", s.handleReplayPatrol)

	r.Get("/api/quota", s.handleQuotaStatus)
	r.Post("/api/quota", s.handleConfigureQuota)

	r.Get("/api/audit", s.handleAudit)
	return r
}
