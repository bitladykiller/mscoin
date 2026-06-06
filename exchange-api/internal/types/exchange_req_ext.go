package types

// OrderValid keeps request validation outside the generated types file so the
// validation rule survives later `goctl` regeneration.
func (r *ExchangeReq) OrderValid() bool {
	if r.Direction == "" || r.Type == "" {
		return false
	}

	return true
}
