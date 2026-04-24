package algoritmos

import (
	"fmt"
	"log/slog"
	"math/rand"
	"sync"
	"time"
)

/*ALGORITMO BarreraSincronizacion
VARIABLES
entero contador <- 0
// Cuenta cuántos procesos han llegadoFEIRNNR - Carrera de
Computación
constante N_TOTAL <- 5
// Meta de hilos necesarios
mutex mtx_barrera
// Protege el acceso al contador
condicion var_cond_barrera
// Donde los hilos esperan
PROCEDIMIENTO LlegarABarrera(id_hilo)
BLOQUEAR(mtx_barrera)
// Paso 1: Poner candado
contador <- contador + 1
SI contador == N_TOTAL ENTONCES
// Paso 2: El último hilo despierta a todos
NOTIFICAR_A_TODOS(var_cond_barrera)
SINO
// Paso 3: Los demás se duermen y sueltan el mutex temporalmente
MIENTRAS contador < N_TOTAL HACER
ESPERAR_EN_CONDICION(var_cond_barrera, mtx_barrera)
FIN MIENTRAS
FIN SI
DESBLOQUEAR(mtx_barrera)
// Paso 4: Quitar candado al salir
FIN PROCEDIMIENTO
FIN ALGORITMO*/

func logBarrera(idHilo int, accion string, evento string) {
	mensaje := fmt.Sprintf("[%s] Hilo %d: %s", accion, idHilo, evento)
	slog.Info(mensaje)
}

func LlegarABarrera(idHilo int, contador *int, mtxBarrera *sync.Mutex, varCondBarrera *sync.Cond) {
	// Paso 1: poner candado
	mtxBarrera.Lock()

	*contador++
	logBarrera(idHilo, "ENTRADA", fmt.Sprintf("llegó a la barrera. Llegados: %d/%d", *contador, N_TOTAL))

	if *contador == N_TOTAL {
		// Paso 2: el último despierta a todos
		logBarrera(idHilo, "NOTIFICA", "¡soy el último! despertando a todos...")
		varCondBarrera.Broadcast()
	} else {
		// Paso 3: los demás se duermen
		logBarrera(idHilo, "ESPERA", "esperando en la barrera...")
		for *contador < N_TOTAL {
			varCondBarrera.Wait()
		}
		logBarrera(idHilo, "SALIDA", "fue despertado, barrera cruzada")
	}

	// Paso 4: quitar candado
	mtxBarrera.Unlock()
}

const N_TOTAL = 5

func BarreraSincronizacion() {
	contador := 0
	var mtxBarrera sync.Mutex
	varCondBarrera := sync.NewCond(&mtxBarrera)
	var wg sync.WaitGroup

	slog.Info("[INICIO] Barrera de sincronización: 5 hilos")

	for i := 1; i <= N_TOTAL; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// Simular llegadas escalonadas
			time.Sleep(time.Duration(rand.Intn(3000)) * time.Millisecond)
			LlegarABarrera(id, &contador, &mtxBarrera, varCondBarrera)
			logBarrera(id, "CONTINUA", "continúa después de la barrera")
		}(i)
	}

	wg.Wait()
	slog.Info("[FIN] Todos los hilos cruzaron la barrera")
}
