package rule

import (
	"strconv"
	"strings"

	"substation/internal/sensor"
)

// Evaluate matches an environment reading against the active rules and fires
// the first matching cascade.
func (s *Service) Evaluate(r sensor.Reading) (bool, error) {
	rules, err := s.List()
	if err != nil {
		return false, err
	}
	for _, rl := range rules {
		if !rl.Enabled || !rl.Active {
			continue
		}
		match, err := matchTrigger(rl.Trigger, r)
		if err != nil {
			continue
		}
		if !match {
			continue
		}
		if _, err := s.Fire(rl.ID); err != nil {
			return true, err
		}
		return true, nil
	}
	return false, nil
}

// matchTrigger parses "temp>35" style triggers against a reading.
func matchTrigger(trigger string, r sensor.Reading) (bool, error) {
	if r.Kind == "" {
		return false, nil
	}
	fields := strings.FieldsFunc(trigger, func(c rune) bool {
		return c == '>' || c == '<' || c == '='
	})
	if len(fields) != 2 {
		return false, nil
	}
	kind := strings.TrimSpace(fields[0])
	if !strings.EqualFold(kind, string(r.Kind)) {
		return false, nil
	}
	want, err := strconv.ParseFloat(strings.TrimSpace(fields[1]), 64)
	if err != nil {
		return false, err
	}
	if strings.Contains(trigger, ">") && r.Value > want {
		return true, nil
	}
	if strings.Contains(trigger, "<") && r.Value < want {
		return true, nil
	}
	return false, nil
}
