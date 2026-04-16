package main

import (
	"fmt"
	"os"
)

// Interface Best Practices and Patterns

// 1. Accept interfaces, return structs
type DataStore interface {
	Save(data string) error
	Load() (string, error)
}

type FileStore struct {
	filename string
}

func (fs *FileStore) Save(data string) error {
	return os.WriteFile(fs.filename, []byte(data), 0644)
}

func (fs *FileStore) Load() (string, error) {
	data, err := os.ReadFile(fs.filename)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func NewFileStore(filename string) *FileStore {
	return &FileStore{filename: filename}
}

// 2. Small, focused interfaces (like io.Reader, io.Writer)
type Processor interface {
	Process() error
}

type Validator interface {
	Validate() error
}

// 3. Interface embedding for extension
type ProcessorValidator interface {
	Processor
	Validator
}

// 4. The "option" pattern using interfaces
type ServerOption interface {
	apply(*Server)
}

type Server struct {
	host string
	port int
}

type hostOption string

func (h hostOption) apply(s *Server) {
	s.host = string(h)
}

func WithHost(host string) ServerOption {
	return hostOption(host)
}

type portOption int

func (p portOption) apply(s *Server) {
	s.port = int(p)
}

func WithPort(port int) ServerOption {
	return portOption(port)
}

func NewServer(options ...ServerOption) *Server {
	s := &Server{
		host: "localhost",
		port: 8080,
	}

	for _, option := range options {
		option.apply(s)
	}

	return s
}

// 5. Mock interfaces for testing
type UserRepository interface {
	GetUser(id int) (string, error)
	SaveUser(id int, name string) error
}

// Real implementation
type RealUserRepo struct{}

func (r *RealUserRepo) GetUser(id int) (string, error) {
	// Real database call
	return "Real User", nil
}

func (r *RealUserRepo) SaveUser(id int, name string) error {
	// Real database call
	return nil
}

// Mock implementation for testing
type MockUserRepo struct {
	users map[int]string
}

func (m *MockUserRepo) GetUser(id int) (string, error) {
	if name, ok := m.users[id]; ok {
		return name, nil
	}
	return "", fmt.Errorf("user not found")
}

func (m *MockUserRepo) SaveUser(id int, name string) error {
	m.users[id] = name
	return nil
}

func processUser(repo UserRepository, id int) error {
	name, err := repo.GetUser(id)
	if err != nil {
		return err
	}
	fmt.Printf("Processing user: %s\n", name)
	return nil
}

func main() {
	// 1. Accept interfaces pattern
	store := NewFileStore("data.txt")
	store.Save("Hello, World!")
	data, _ := store.Load()
	fmt.Println("Loaded data:", data)

	// 4. Option pattern
	server := NewServer(
		WithHost("example.com"),
		WithPort(9000),
	)
	fmt.Printf("Server: %+v\n", server)

	// 5. Testing with mocks
	mockRepo := &MockUserRepo{
		users: make(map[int]string),
	}
	mockRepo.SaveUser(1, "Test User")
	processUser(mockRepo, 1)

	// Real implementation
	realRepo := &RealUserRepo{}
	processUser(realRepo, 1)
}
