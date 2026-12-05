package events

type FeatureToggled struct {
	Feature string
	Active  bool
}

func (e FeatureToggled) Activity() (string, string) {
	if e.Active {
		return "feature.activated", "Menyalakan fitur " + e.Feature
	}

	return "feature.deactivated", "Mematikan fitur " + e.Feature
}
