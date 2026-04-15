package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tianchangNorth/curlmgr/internal/model"
)

type Store struct {
	PackagesPath   string
	OperationsPath string
}

func New(stateDir string) Store {
	return Store{
		PackagesPath:   filepath.Join(stateDir, "packages.json"),
		OperationsPath: filepath.Join(stateDir, "operations.json"),
	}
}

func (s Store) LoadPackages() (model.PackagesState, error) {
	if _, err := os.Stat(s.PackagesPath); os.IsNotExist(err) {
		return model.PackagesState{Packages: map[string]model.PackageState{}}, nil
	}
	b, err := os.ReadFile(s.PackagesPath)
	if err != nil {
		return model.PackagesState{}, fmt.Errorf("read packages state: %w", err)
	}
	var v model.PackagesState
	if err := json.Unmarshal(b, &v); err != nil {
		return model.PackagesState{}, fmt.Errorf("parse packages state: %w", err)
	}
	if v.Packages == nil {
		v.Packages = map[string]model.PackageState{}
	}
	return v, nil
}

func (s Store) SavePackages(v model.PackagesState) error {
	return writeJSONAtomic(s.PackagesPath, v)
}

func (s Store) LoadOperations() ([]model.OperationRecord, error) {
	if _, err := os.Stat(s.OperationsPath); os.IsNotExist(err) {
		return []model.OperationRecord{}, nil
	}
	b, err := os.ReadFile(s.OperationsPath)
	if err != nil {
		return nil, fmt.Errorf("read operations state: %w", err)
	}
	var ops []model.OperationRecord
	if err := json.Unmarshal(b, &ops); err != nil {
		return nil, fmt.Errorf("parse operations state: %w", err)
	}
	return ops, nil
}

func (s Store) AppendOperation(op model.OperationRecord) error {
	ops, err := s.LoadOperations()
	if err != nil {
		return err
	}
	ops = append(ops, op)
	return writeJSONAtomic(s.OperationsPath, ops)
}

func writeJSONAtomic(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	return nil
}
