package calendarbuilder

import (
	"errors"

	"calendar/internal/providerloader"
	"calendar/internal/syncstate"
)

type Runtime struct {
	Provider providerloader.Provider
	State    *syncstate.State
}

func Build(provider providerloader.Provider) (*Runtime, error) {
	if !providerloader.Usable(provider) {
		return nil, errors.New("calendar provider is required")
	}
	return &Runtime{Provider: provider, State: syncstate.New()}, nil
}
