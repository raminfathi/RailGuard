package domain

// Locomotive represents a locomotive in the train composition.
type Locomotive struct {
	ID             string  `json:"id"`
	Number         int     `json:"number"`
	Weight         float64 `json:"weight"`
	BrakeWeight    float64 `json:"brake_weight"`
	Length         float64 `json:"length"`
	Axles          int     `json:"axles"`
	IsHot          bool    `json:"is_hot"`
	IsBrakeHealthy bool    `json:"is_brake_healthy"`
}

// EffectiveLength returns the locomotive length with a safe fallback for legacy records.
func (l Locomotive) EffectiveLength() float64 {
	if l.Length > 0 {
		return l.Length
	}
	return 20.0
}

// EffectiveAxles returns the locomotive axle count with a safe fallback.
func (l Locomotive) EffectiveAxles() int {
	if l.Axles > 0 {
		return l.Axles
	}
	return 6
}

// PresetLocomotives provides quick presets for common locomotives in Iran Railways.
func PresetLocomotives() []Locomotive {
	return []Locomotive{
		{ID: "GT26 (GM)", Weight: 120, BrakeWeight: 96, Length: 20.4, Axles: 6, IsHot: true, IsBrakeHealthy: true},
		{ID: "AD43C (Alstom)", Weight: 132, BrakeWeight: 105, Length: 21.0, Axles: 6, IsHot: true, IsBrakeHealthy: true},
		{ID: "G22 / G12", Weight: 80, BrakeWeight: 64, Length: 14.2, Axles: 4, IsHot: true, IsBrakeHealthy: true},
		{ID: "GE (C30-7i)", Weight: 132, BrakeWeight: 105, Length: 20.5, Axles: 6, IsHot: true, IsBrakeHealthy: true},
		{ID: "Siemens ER24", Weight: 86, BrakeWeight: 78, Length: 19.3, Axles: 4, IsHot: true, IsBrakeHealthy: true},
	}
}
