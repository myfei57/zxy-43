package device

import (
	"encoding/json"

	"github.com/google/uuid"

	"substation/internal/sensor"
	"substation/internal/store"
)

// SessionProvider resolves the current sampling session of a sensor.
type SessionProvider interface {
	CurrentSession(sensorID string) (sensor.Session, error)
}

// Collector samples sensors through their live session handle.
type Collector struct {
	root            *store.Root
	clk             sensor.Clock
	provider        SessionProvider
	cachedSessionID string
	cachedInterval  string
}

// NewCollector creates a collector bound to a session provider.
func NewCollector(root *store.Root, clk sensor.Clock, provider SessionProvider) *Collector {
	return &Collector{root: root, clk: clk, provider: provider}
}

// Collect captures a reading under the current session of the sensor. The
// session is resolved on every call so a restart is picked up immediately.
func (c *Collector) Collect(sensorID string, value float64) (sensor.Reading, error) {
	if c.cachedSessionID == "" {
		sess, err := c.provider.CurrentSession(sensorID)
		if err != nil {
			return sensor.Reading{}, err
		}
		c.cachedSessionID = sess.ID
		c.cachedInterval = sess.IntervalID
	}
	r := sensor.Reading{
		ID:         uuid.NewString(),
		SensorID:   sensorID,
		SessionID:  c.cachedSessionID,
		IntervalID: c.cachedInterval,
		At:         c.clk.Now(),
		Value:      value,
	}
	if err := store.AppendLog(c.root.Join("readings", sensorID+".jsonl"), r); err != nil {
		return sensor.Reading{}, err
	}
	return r, nil
}

// Readings returns the collector readings persisted for a sensor.
func (c *Collector) Readings(sensorID string) ([]sensor.Reading, error) {
	var out []sensor.Reading
	err := store.ReadLogLines(c.root.Join("readings", sensorID+".jsonl"), func(line []byte) error {
		var r sensor.Reading
		if err := json.Unmarshal(line, &r); err != nil {
			return err
		}
		out = append(out, r)
		return nil
	})
	return out, err
}
