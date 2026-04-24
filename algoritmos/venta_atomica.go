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
	const N_TAREAS = 5
	const M_VENTAS = 1000000
	const ESPERADO = N_TAREAS * M_VENTAS
	const REPETICIONES = 10

	var resultados []int
	var correctos int = 0

	slog.Info(fmt.Sprintf("[INICIO] Venta atómica: %d ejecuciones de %d tareas x %d ventas = %d esperado",
		REPETICIONES, N_TAREAS, M_VENTAS, ESPERADO))

	// Ejecutar 10 veces
	for ejecucion := 1; ejecucion <= REPETICIONES; ejecucion++ {

		ventaInicio = time.Now()
		var boletos_vendidos int = 0
		var mutex sync.Mutex
		var wg sync.WaitGroup

		// INICIAR_TAREA
		for j := 1; j <= N_TAREAS; j++ {
			wg.Add(1)
			go EjecutarVenta(j, &boletos_vendidos, &mutex, M_VENTAS, &wg)
		}

		wg.Wait()

		resultados = append(resultados, boletos_vendidos)

		esValido := "OK"
		if boletos_vendidos != ESPERADO {
			esValido = "X"
		} else {
			correctos++
		}
		//imprimir tiempo de ejecución y validación
		timeNow := time.Now()
		slog.Info(fmt.Sprintf("[EJECUCION %d] Total vendido: %d, Tiempo: %s, Validación: %s",
			ejecucion, boletos_vendidos, timeNow.Sub(ventaInicio), esValido))
	}

	// Mostrar resumen
	slog.Info("══════════════════════════════════════════")
	slog.Info(fmt.Sprintf("[VALIDACION] MutexCounter: %d/%d ejecuciones correctas", correctos, REPETICIONES))
	slog.Info(fmt.Sprintf("[VALIDACION] Valor esperado: %d", ESPERADO))
	for i, resultado := range resultados {
		status := "CORRECTO"
		if resultado != ESPERADO {
			status = "ERROR"
		}
		slog.Info(fmt.Sprintf("  Ejecucion %d: %d [%s]", i+1, resultado, status))
	}
	slog.Info("══════════════════════════════════════════")
}

// VERSIÓN SECUENCIAL: Sin concurrencia
func VentaAtomicaSecuencial() {
	const M_VENTAS = 5000000
	const ESPERADO = M_VENTAS

	slog.Info("[INICIO-SECUENCIAL] Venta atómica: 1 tarea x 5,000,000 ventas (EJECUCION SECUENCIAL)")

	ventaInicio = time.Now()
	var boletos_vendidos int = 0

	for i := 1; i <= M_VENTAS; i++ {
		boletos_vendidos++
	}

	tiempoTotal := time.Since(ventaInicio)
	esValido := "✓"
	if boletos_vendidos != ESPERADO {
		esValido = "✗"
	}

	slog.Info(fmt.Sprintf("[SECUENCIAL] Total vendido: %d", boletos_vendidos))
	slog.Info(fmt.Sprintf("[SECUENCIAL] Tiempo total: %s", tiempoTotal))
	slog.Info(fmt.Sprintf("[SECUENCIAL] Validación: %s", esValido))
	slog.Info("══════════════════════════════════════════")
}
