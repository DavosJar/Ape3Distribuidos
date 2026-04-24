package main

import (
	"sync"
)

// LogWriter es un buffer thread-safe que almacena logs
type LogWriter struct {
	mu      sync.Mutex
	logs    []string
	maxLogs int
}

// NewLogWriter crea un nuevo buffer de logs
func NewLogWriter(maxSize int) *LogWriter {
	return &LogWriter{
		logs:    make([]string, 0, maxSize),
		maxLogs: maxSize,
	}
}

// Write agrega un log al buffer
func (lw *LogWriter) Write(message string) {
	lw.mu.Lock()
	defer lw.mu.Unlock()

	lw.logs = append(lw.logs, message)

	// Limitar el tamaño del buffer (FIFO)
	if len(lw.logs) > lw.maxLogs {
		lw.logs = lw.logs[len(lw.logs)-lw.maxLogs:]
	}
}

// GetLogs devuelve una copia de todos los logs
func (lw *LogWriter) GetLogs() []string {
	lw.mu.Lock()
	defer lw.mu.Unlock()

	// Devolver una copia para evitar condiciones de carrera
	result := make([]string, len(lw.logs))
	copy(result, lw.logs)
	return result
}

// Clear limpia todos los logs
func (lw *LogWriter) Clear() {
	lw.mu.Lock()
	defer lw.mu.Unlock()

	lw.logs = make([]string, 0, lw.maxLogs)
}
