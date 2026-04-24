package algoritmos

import (
	"fmt"
	"log/slog"
	"sync"
	"time"
)

var ventaInicio time.Time
var ventaMutex sync.Mutex

func logVenta(tarea int, accion string, evento string) {
	mensaje := fmt.Sprintf("[%s] Tarea %d: %s", accion, tarea, evento)
	slog.Info(mensaje)
}

// PROCEDIMIENTO EjecutarVenta()
func EjecutarVenta(tarea int, boletos_vendidos *int, mutex *sync.Mutex, m_ventas int, wg *sync.WaitGroup) {
	defer wg.Done()
	logVenta(tarea, "INICIO", "inicia venta")

	checkpoint := m_ventas / 4
	if checkpoint == 0 {
		checkpoint = 1
	}

	for i := 1; i <= m_ventas; i++ {
		mutex.Lock()
		*boletos_vendidos = *boletos_vendidos + 1
		mutex.Unlock()
	}

	logVenta(tarea, "FIN", fmt.Sprintf("finaliza - vendidos: %d", m_ventas))
}

// ALGORITMO VentaAtómica
func VentaAtomica() {
	ventaInicio = time.Now()
	var boletos_vendidos int = 0
	var mutex sync.Mutex // Definir objeto Mutex (cerrojo)
	const N_TAREAS = 5
	const M_VENTAS = 1000000
	var wg sync.WaitGroup

	slog.Info("[INICIO] Venta atómica: 5 tareas")

	// INICIAR_TAREA
	for j := 1; j <= N_TAREAS; j++ {
		wg.Add(1)
		go EjecutarVenta(j, &boletos_vendidos, &mutex, M_VENTAS, &wg)
	}

	wg.Wait()
	slog.Info(fmt.Sprintf("[FIN] Total vendido: %d entradas", N_TAREAS*M_VENTAS))
}
