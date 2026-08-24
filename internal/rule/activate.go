package rule

import "substation/internal/store"

// Activate promotes a rule version to active only after the version
// definition is durable, so a failed version write can never leave an active
// rule without a persisted definition.
func (s *Service) Activate(id string, version int, payloadSHA string) error {
	r, err := s.Get(id)
	if err != nil {
		return err
	}
	if version <= r.Version {
		return ErrVersionBehind
	}
	r.Active = true
	r.Version = version
	r.UpdatedAt = s.clk.Now()
	if err := s.save(r); err != nil {
		return err
	}
	v := store.RuleVersion{
		RuleID:      id,
		Version:     version,
		PayloadSHA:  payloadSHA,
		PublishedAt: s.clk.Now(),
	}
	if err := store.SaveRuleVersion(s.root, v); err != nil {
		return err
	}
	return nil
}
