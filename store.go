package main

import (
	"strconv"
	"sync"
	"time"

	"go.uber.org/zap"
)

type Store struct {
	db     map[string]string
	mu     sync.RWMutex
	ttls   map[string]time.Time
	logger *zap.Logger
}

func NewStore(logger *zap.Logger) *Store {
	return &Store{
		logger: logger,
		db:     make(map[string]string),
		ttls:   make(map[string]time.Time),
	}
}

const InvalidNumberOfArguments string = "invalid number of arguments"

func (s *Store) Ping(w *RESPWriter) {
	s.logger.Info("PONG")
	w.WriteSimpleString("PONG")
}

func (s *Store) Echo(w *RESPWriter, args []Value) {
	if len(args) == 0 {
		s.logger.Error(InvalidNumberOfArguments)
		w.WriteError(InvalidNumberOfArguments)
		return
	}

	s.logger.Info("Server Echoed", zap.String("value", args[0].str))
	w.WriteBulkString(args[0].str)
}

func (s *Store) Set(w *RESPWriter, args []Value) {
	if len(args) < 2 {
		s.logger.Error(InvalidNumberOfArguments)
		w.WriteError(InvalidNumberOfArguments)
		return
	}

	key := args[0].str
	value := args[1].str

	s.mu.Lock()
	defer s.mu.Unlock()

	s.db[key] = value
	delete(s.ttls, key)

	s.logger.Info("SET new  key, value", zap.String("key", key), zap.String("value", value))
	w.WriteSimpleString("OK")
}

func (s *Store) Get(w *RESPWriter, args []Value) {
	if len(args) < 1 {
		s.logger.Error(InvalidNumberOfArguments)
		w.WriteError(InvalidNumberOfArguments)
	}

	key := args[0].str

	s.mu.RLock()
	defer s.mu.RUnlock()

	value, exists := s.db[key]
	if !exists {
		s.logger.Info("item does not exist with this key", zap.String("key", key))
		w.WriteNull()
		return
	}

	s.logger.Info("Found item with key", zap.String("key", key), zap.String("value", value))
	w.WriteBulkString(value)
}

func (s *Store) Del(w *RESPWriter, args []Value) {
	if len(args) < 1 {
		s.logger.Error(InvalidNumberOfArguments)
		w.WriteError(InvalidNumberOfArguments)
	}

	keys := make([]string, len(args))

	for i, a := range args {
		keys[i] = a.str
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	deleted := 0
	for _, key := range keys {
		if _, ok := s.db[key]; ok {
			delete(s.db, key)
			deleted++
		}
	}

	s.logger.Info("Deleted key(s)", zap.Int("deleted", deleted))
	w.WriteBulkString(strconv.Itoa(deleted))
}
