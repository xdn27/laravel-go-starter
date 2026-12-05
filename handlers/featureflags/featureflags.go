package featureflags

import (
	"go.laravel.com/event"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/events"
	"app/features"
)

type FeatureState struct {
	Active bool `json:"active"`
}

type listedFeature struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Active      bool   `json:"active"`
}

func Index(r *web.Request) *web.Response {
	listed := make([]listedFeature, len(features.Toggles))
	for i, toggle := range features.Toggles {
		active, err := feature.Active(r, toggle.Flag)
		if err != nil {
			return web.Fail(err)
		}
		listed[i] = listedFeature{toggle.Flag.Name(), toggle.Label, toggle.Description, active}
	}

	return inertia.Render("Features/Index", inertia.Props{"toggles": listed})
}

func Update(r *web.Request) *web.Response {
	toggle, ok := features.FindToggle(r.PathValue("feature"))
	if !ok {
		return web.Abort(404)
	}

	state, err := r.Bind[FeatureState]()
	if err != nil {
		return web.Fail(err)
	}

	if state.Active {
		err = feature.Activate(r, toggle.Flag)
	} else {
		err = feature.Deactivate(r, toggle.Flag)
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.FeatureToggled{Feature: toggle.Label, Active: state.Active}); err != nil {
		return web.Fail(err)
	}

	status := "dimatikan"
	if state.Active {
		status = "dinyalakan"
	}
	inertia.Flash(r, "success", toggle.Label+" "+status+".")

	return web.RedirectRoute("features.index")
}
