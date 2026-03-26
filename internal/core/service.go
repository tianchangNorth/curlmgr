package core

import (
	"curlmgr/internal/fsx"
	"curlmgr/internal/state"
)

type Service struct {
	Paths fsx.Paths
	Store state.Store
}

func NewService() (Service, error) {
	paths, err := fsx.ResolvePaths()
	if err != nil {
		return Service{}, err
	}
	if err := fsx.EnsureDirs(paths); err != nil {
		return Service{}, err
	}
	return Service{Paths: paths, Store: state.New(paths.State)}, nil
}
