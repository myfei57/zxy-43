package device

// InvolvedDevices resolves a list of device IDs in the given order. It is the
// single source of truth for the linkage restore scope.
func (s *Service) InvolvedDevices(ids []string) ([]Device, error) {
	out := make([]Device, 0, len(ids))
	for _, id := range ids {
		d, err := s.Get(id)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}
