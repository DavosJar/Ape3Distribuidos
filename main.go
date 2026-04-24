package main

import (
	"concurrencia/algoritmos"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

// SimpleHandler captura logs en un buffer para mostrar en el navegador
type SimpleHandler struct {
	logWriter *LogWriter
}

func (h *SimpleHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= slog.LevelInfo
}

func (h *SimpleHandler) Handle(_ context.Context, r slog.Record) error {
	message := r.Message
	h.logWriter.Write(message)
	// También imprimir a stdout para debugging
	_, err := fmt.Fprintf(os.Stdout, "%s\n", message)
	return err
}

func (h *SimpleHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *SimpleHandler) WithGroup(name string) slog.Handler {
	return h
}

// HTML simple embebido como string
const htmlContent = `<!DOCTYPE html>
<html lang="es">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Algoritmos de Concurrencia</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            height: 100vh;
            margin: 0;
            padding: 0;
            display: flex;
            justify-content: center;
            align-items: flex-start;
            overflow: hidden;
        }
        
        .container {
            background: white;
            border-radius: 0;
            box-shadow: none;
            padding: 16px;
            width: 100%;
            height: 100%;
            max-width: 100%;
            display: flex;
            flex-direction: column;
            gap: 12px;
        }
        
        h1 {
            color: #333;
            margin: 0;
            padding: 0;
            text-align: center;
            font-size: 18px;
            flex-shrink: 0;
            order: 1;
        }
        
        .form-group {
            margin: 0;
        }
        
        label {
            display: block;
            margin-bottom: 4px;
            color: #333;
            font-weight: 600;
            font-size: 12px;
        }
        
        select {
            width: 100%;
            padding: 8px;
            border: 2px solid #e0e0e0;
            border-radius: 4px;
            font-size: 12px;
            background-color: white;
            cursor: pointer;
            transition: border-color 0.3s;
        }
        
        select:hover {
            border-color: #667eea;
        }
        
        select:focus {
            outline: none;
            border-color: #667eea;
            box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
        }
        
        button {
            width: 100%;
            padding: 8px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            border-radius: 4px;
            font-size: 13px;
            font-weight: 600;
            cursor: pointer;
            transition: all 0.3s;
            flex-shrink: 0;
        }
        
        button:hover:not(:disabled) {
            transform: translateY(-2px);
            box-shadow: 0 10px 20px rgba(102, 126, 234, 0.3);
        }
        
        button:disabled {
            opacity: 0.6;
            cursor: not-allowed;
        }
        
        .response {
            margin: 0;
            padding: 8px;
            border-radius: 4px;
            text-align: center;
            font-weight: 600;
            display: none;
            font-size: 12px;
            flex-shrink: 0;
        }
        
        .response.success {
            background: #d4edda;
            color: #155724;
            display: block;
        }
        
        .response.error {
            background: #f8d7da;
            color: #721c24;
            display: block;
        }
        
        .info {
            margin: 0;
            padding: 8px;
            background: #f0f0f0;
            border-radius: 4px;
            font-size: 10px;
            color: #666;
            line-height: 1.4;
            flex-shrink: 0;
            order: 4;
        }
        
        .logs-container {
            border: 2px solid #e0e0e0;
            border-radius: 4px;
            overflow: hidden;
            display: none;
            flex: 1;
            min-height: 0;
            order: 3;
            flex-direction: column;
        }
        
        .logs-container.active {
            display: flex;
        }
        
        .logs-header {
            background: #667eea;
            color: white;
            padding: 8px;
            font-weight: 600;
            font-size: 12px;
            flex-shrink: 0;
        }
        
        .logs-content {
            background: #1e1e1e;
            color: #00ff00;
            font-family: 'Courier New', monospace;
            font-size: 11px;
            padding: 8px;
            flex: 1;
            overflow-y: auto;
            line-height: 1.4;
            min-height: 0;
        }
        
        .logs-content::-webkit-scrollbar {
            width: 8px;
        }
        
        .logs-content::-webkit-scrollbar-track {
            background: #333;
        }
        
        .logs-content::-webkit-scrollbar-thumb {
            background: #667eea;
            border-radius: 4px;
        }
        
        .logs-content::-webkit-scrollbar-thumb:hover {
            background: #764ba2;
        }
        
        .log-line {
            white-space: pre-wrap;
            word-wrap: break-word;
        }
        
        #algoForm {
            order: 2;
            display: flex;
            flex-direction: column;
            gap: 8px;
            flex-shrink: 0;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🔄 Algoritmos de Concurrencia</h1>
        
        <form id="algoForm">
            <div class="form-group">
                <label for="algorithm">Seleccionar Algoritmo:</label>
                <select id="algorithm" name="algorithm" required>
                    <option value="">-- Selecciona un algoritmo --</option>
                    <option value="VentaAtomica">Venta Atómica</option>
                    <option value="ControlGimnasio">Control de Gimnasio</option>
                    <option value="Panaderia">Panadería</option>
                    <option value="TablonNotas">Tablón de Notas</option>
                    <option value="BarreraSincronizacion">Barrera de Sincronización</option>
                </select>
            </div>
            
            <button type="submit" id="runBtn">Ejecutar</button>
            
            <div id="response" class="response"></div>
        </form>
        
        <div class="logs-container" id="logsContainer">
            <div class="logs-header">📋 Logs de Ejecución</div>
            <div class="logs-content" id="logsContent"></div>
        </div>
        
        <div class="info">
            <strong>ℹ️ Nota:</strong> Los logs de ejecución aparecerán en el área de arriba en tiempo real. Presiona el botón para ejecutar el algoritmo seleccionado.
        </div>
    </div>
    
    <script>
        let pollingInterval = null;
        
        // Función para hacer polling de los logs
        async function pollLogs() {
            try {
                const response = await fetch('/api/logs');
                const data = await response.json();
                
                if (data.logs && Array.isArray(data.logs)) {
                    const logsContent = document.getElementById('logsContent');
                    logsContent.innerHTML = data.logs
                        .map(function(log) {
                            const div = document.createElement('div');
                            div.className = 'log-line';
                            div.textContent = log;
                            return div.outerHTML;
                        })
                        .join('');
                    
                    // Auto-scroll al final
                    logsContent.scrollTop = logsContent.scrollHeight;
                }
            } catch (error) {
                console.error('Error polling logs:', error);
            }
        }
        
        document.getElementById('algoForm').addEventListener('submit', async (e) => {
            e.preventDefault();
            
            const algo = document.getElementById('algorithm').value;
            const btn = document.getElementById('runBtn');
            const responseDiv = document.getElementById('response');
            const logsContainer = document.getElementById('logsContainer');
            const logsContent = document.getElementById('logsContent');
            
            if (!algo) {
                responseDiv.textContent = 'Selecciona un algoritmo';
                responseDiv.className = 'response error';
                return;
            }
            
            btn.disabled = true;
            responseDiv.className = 'response';
            responseDiv.textContent = 'Ejecutando...';
            
            // Limpiar logs en el servidor
            try {
                await fetch('/api/logs/clear', {
                    method: 'POST'
                });
            } catch (error) {
                console.error('Error clearing logs:', error);
            }
            
            // Limpiar logs anteriores en la UI y mostrar contenedor
            logsContent.innerHTML = '';
            logsContainer.classList.add('active');
            
            // Iniciar polling de logs
            if (pollingInterval) clearInterval(pollingInterval);
            pollingInterval = setInterval(pollLogs, 500);
            
            try {
                const response = await fetch('/run', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify({ algorithm: algo })
                });
                
                const data = await response.json();
                
                if (response.ok) {
                    responseDiv.textContent = '✅ ' + data.status;
                    responseDiv.className = 'response success';
                } else {
                    responseDiv.textContent = '❌ ' + (data.error || 'Error desconocido');
                    responseDiv.className = 'response error';
                }
            } catch (error) {
                responseDiv.textContent = '❌ Error: ' + error.message;
                responseDiv.className = 'response error';
            } finally {
                btn.disabled = false;
                // Detener polling después de un tiempo
                setTimeout(function() {
                    if (pollingInterval) clearInterval(pollingInterval);
                }, 3000);
            }
        });
    </script>
</body>
</html>`

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, htmlContent)
}

// Variable global para el LogWriter (se inicializa en main)
var globalLogWriter *LogWriter

func handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Only GET allowed"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	logs := globalLogWriter.GetLogs()
	json.NewEncoder(w).Encode(map[string][]string{"logs": logs})
}

func handleClearLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Only POST or DELETE allowed"})
		return
	}

	globalLogWriter.Clear()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "Logs cleared"})
}

func handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Only POST allowed"})
		return
	}

	var req struct {
		Algorithm string `json:"algorithm"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request"})
		return
	}

	// Ejecutar el algoritmo
	switch req.Algorithm {
	case "VentaAtomica":
		fmt.Println("============= VENTA ATOMICA =============")
		algoritmos.VentaAtomica()
		fmt.Println("============= VENTA ATOMICA SECUENCIAL =============")
		algoritmos.VentaAtomicaSecuencial()
	case "ControlGimnasio":
		fmt.Println("============= CONTROL GIMNASIO =============")
		algoritmos.ControlGimnasio()
		fmt.Println("============= CONTROL GIMNASIO SECUENCIAL =============")
		algoritmos.ControlGimnasioSecuencial()
	case "Panaderia":
		fmt.Println("============= PANADERIA =============")
		algoritmos.Panaderia()
		fmt.Println("============= PANADERIA SECUENCIAL =============")
		algoritmos.PanaderiaSecuencial()
	case "TablonNotas":
		fmt.Println("============= TABLON DE NOTAS =============")
		algoritmos.TablonNotas()
		fmt.Println("============= TABLON DE NOTAS SECUENCIAL =============")
		algoritmos.TablonNotasSecuencial()
	case "BarreraSincronizacion":
		fmt.Println("============= BARRERA DE SINCRONIZACION =============")
		algoritmos.BarreraSincronizacion()
		fmt.Println("============= BARRERA DE SINCRONIZACION SECUENCIAL =============")
		algoritmos.BarreraSincronizacionSecuencial()
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unknown algorithm"})
		return
	}

	// Respuesta exitosa
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "Algoritmo ejecutado correctamente"})
}

func main() {
	// Crear el buffer de logs
	globalLogWriter = NewLogWriter(1000) // Máximo 1000 logs

	// Configurar logger con el SimpleHandler que captura logs
	handler := &SimpleHandler{logWriter: globalLogWriter}
	logger := slog.New(handler)
	slog.SetDefault(logger)

	// Rutas HTTP
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/run", handleRun)
	http.HandleFunc("/api/logs", handleLogs)
	http.HandleFunc("/api/logs/clear", handleClearLogs)

	// Iniciar servidor
	addr := ":8080"
	fmt.Printf("🚀 Servidor iniciado en http://localhost:8080\n")
	fmt.Println("Los logs de los algoritmos aparecerán en el navegador")
	fmt.Println("-------------------------------------------")

	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Printf("Error al iniciar servidor: %v\n", err)
		os.Exit(1)
	}
}
