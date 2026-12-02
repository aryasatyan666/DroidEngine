package instance

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

var (
	ErrInvalidName = errors.New("invalid instance name")
	ErrDuplicate   = errors.New("instance already exists")
	ErrNotFound    = errors.New("instance not found")
	ErrResource    = errors.New("invalid CPU or RAM")
	ErrState       = errors.New("instance is already provisioned")

	validName = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
)

// Konfigurasi instance Android
type Instance struct {
	Name  string `json:"name"`
	CPU   int    `json:"cpu"`
	RAM   int    `json:"ram"`
	State string `json:"state"`
}

type Manager struct {
	mu        sync.Mutex
	file      string
	instances []Instance
}

// Inisialisasi instance manager
func NewManager() (*Manager, error) {
	dir := os.Getenv("XDG_DATA_HOME")

	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}

		dir = filepath.Join(home, ".local", "share")
	}

	dir = filepath.Join(dir, "droidengine")

	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}

	manager := &Manager{
		file:      filepath.Join(dir, "instances.json"),
		instances: []Instance{},
	}

	data, err := os.ReadFile(manager.file)

	if err == nil {
		if err := json.Unmarshal(data, &manager.instances); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	return manager, nil
}

// Menyimpan konfigurasi secara atomik
func (m *Manager) save() error {
	data, err := json.MarshalIndent(m.instances, "", "  ")
	if err != nil {
		return err
	}

	file, err := os.CreateTemp(
		filepath.Dir(m.file), ".instances-*",
	)
	if err != nil {
		return err
	}

	defer os.Remove(file.Name())

	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(file.Name(), m.file)
}

// Membuat instance baru
func (m *Manager) Create(name string, cpu, ram int) (Instance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !validName.MatchString(name) {
		return Instance{}, ErrInvalidName
	}

	if cpu < 1 || ram < 128 {
		return Instance{}, ErrResource
	}

	for _, item := range m.instances {
		if item.Name == name {
			return Instance{}, ErrDuplicate
		}
	}

	item := Instance{
		Name:  name,
		CPU:   cpu,
		RAM:   ram,
		State: "unprovisioned",
	}

	m.instances = append(m.instances, item)

	if err := m.save(); err != nil {
		m.instances = m.instances[:len(m.instances)-1]
		return Instance{}, err
	}

	return item, nil
}

// Menampilkan semua instance
func (m *Manager) List() []Instance {
	m.mu.Lock()
	defer m.mu.Unlock()

	return append([]Instance{}, m.instances...)
}

// Mengubah CPU dan RAM instance
func (m *Manager) Configure(name string, cpu, ram int) (Instance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if cpu < 1 || ram < 128 {
		return Instance{}, ErrResource
	}

	for i := range m.instances {
		if m.instances[i].Name == name {

			if m.instances[i].State != "unprovisioned" {
				return Instance{}, ErrState
			}

			old := m.instances[i]

			m.instances[i].CPU = cpu
			m.instances[i].RAM = ram

			if err := m.save(); err != nil {
				m.instances[i] = old
				return Instance{}, err
			}

			return m.instances[i], nil
		}
	}

	return Instance{}, ErrNotFound
}

// Menghapus konfigurasi instance
func (m *Manager) Delete(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, item := range m.instances {
		if item.Name == name {

			if item.State != "unprovisioned" {
				return ErrState
			}

			old := append([]Instance{}, m.instances...)

			m.instances = append(
				m.instances[:i],
				m.instances[i+1:]...,
			)

			if err := m.save(); err != nil {
				m.instances = old
				return err
			}

			return nil
		}
	}

	return ErrNotFound
}
