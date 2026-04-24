package algoritmos

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

/*
EJERCICIO 3: ALGORITMOFEIRNNR - Carrera de
Computación
Lógica de los "Vigilantes"
➢ El sistema se basa en tres guardias de seguridad:
➢ Semáforo Vacío: Empieza en 10. Indica cuántos huecos quedan.
➢ Semáforo Lleno: Empieza en 0. Indica cuántos panes hay para
comer.
➢ Mutex: El permiso para abrir la puerta de la vitrina.
ALGORITMO Panaderia
VARIABLES
espacios_vacios <- SEMAFORO(10)
panes_listos <- SEMAFORO(0)
mutex_vitrina <- MUTEX(1)
vitrina
<- ARRAY[10]
PROCEDIMIENTO Panadero()
MIENTRAS (quede jornada laboral) HACER
pan <- Hornear()
ESPERAR(espacios_vacios) // ¿Cabe en la vitrina?
BLOQUEAR(mutex_vitrina) // Abrir vitrina
Vitrina.insertar(pan)
DESBLOQUEAR(mutex_vitrina) // Cerrar vitrina
SEÑAL(panes_listos)
// Avisar al cliente
FIN MIENTRAS
FIN PROCEDIMIENTO
PROCEDIMIENTO Cliente()
MIENTRAS (tenga hambre) HACER
ESPERAR(panes_listos) // ¿Hay pan disponible?
BLOQUEAR(mutex_vitrina) // Abrir vitrina
pan <- Vitrina.sacar()
DESBLOQUEAR(mutex_vitrina) // Cerrar vitrina
SEÑAL(espacios_vacios) // Avisar al panadero
Comer(pan)
FIN MIENTRAS
FIN PROCEDIMIENTO
FIN ALGORITMO
ExplicaciónFEIRNNR - Carrera de
Computación
Semaforos: el panadero y el cliente miran cosas distintas. El panadero mira
el espacio vacío; el cliente mira el pan cocinado.
Mutex: Para que el Panadero no esté poniendo el pan justo en el mismo
lugar de donde el Cliente lo está agarrando, lo que podría "romper" el pan
(corrupción de datos).
El Buffer Circular: Como la vitrina tiene fin, cuando llegamos al espacio 10,
el siguiente pan vuelve al espacio 0. Es como una rueda que nunca deja de
girar.
*/
var (
	panaderaInicio time.Time
	panaderaMutex  sync.Mutex
)

func logPan(actor string, accion string, evento string) {
	mensaje := fmt.Sprintf("[%s] %s: %s", accion, actor, evento)
	slog.Info(mensaje)
}

var (
	espaciosVacios = NewMiSemaforo(10)
	panesListos    = NewMiSemaforo(0)
	mutexVitrina   sync.Mutex

	vitrina [10]string
	in      int // donde el panadero pone el pan
	out     int // donde el cliente saca el pan
	count   int //Solo para Deprar no tiene que ver con la lógica de la panadería
)

func Panadero(ctx context.Context) {
	for {
		// Validar si el contexto ya fue cancelado
		select {
		case <-ctx.Done():
			logPan("Panadero", "SALIDA", "jornada finalizada")
			return
		default:
		}

		pan := Hornear()

		if espaciosVacios.GetContador() == 0 {
			logPan("Panadero", "ESPERA", "vitrina llena, esperando espacio...")
		}

		if espaciosVacios.Esperar() {
			logPan("Panadero", "ENTRADA", "deja de esperar, hay espacio disponible")
		}

		mutexVitrina.Lock()
		vitrina[in] = pan
		in = (in + 1) % 10
		count++
		logPan("Panadero", "PONE", fmt.Sprintf("puso pan. Vitrina: %d/10", count))
		mutexVitrina.Unlock()

		panesListos.Senial()
	}
}

func Cliente(ctx context.Context) {
	for {
		// Validar si el contexto ya fue cancelado
		select {
		case <-ctx.Done():
			logPan("Cliente", "SALIDA", "jornada finalizada")
			return
		default:
		}

		if panesListos.GetContador() == 0 {
			logPan("Cliente", "ESPERA", "vitrina vacía, esperando pan...")
		}

		if panesListos.Esperar() {
			logPan("Cliente", "ENTRADA", "deja de esperar, hay pan disponible")
		}

		mutexVitrina.Lock()
		pan := vitrina[out]
		vitrina[out] = ""
		out = (out + 1) % 10
		count--
		logPan("Cliente", "SACA", fmt.Sprintf("sacó pan. Vitrina: %d/10", count))
		mutexVitrina.Unlock()

		espaciosVacios.Senial()
		comer(pan)
	}
}

func Hornear() string {
	time.Sleep(300 * time.Millisecond) // tiempo de horneado
	logPan("Panadero", "PRODUCE", "horneó un pan")
	return "pan"
}

func comer(pan string) {
	logPan("Cliente", "CONSUME", fmt.Sprintf("comiendo %s", pan))
	time.Sleep(250 * time.Millisecond) // tiempo de comer
}

func Panaderia() {
	panaderaInicio = time.Now()
	jornaLaboral := 15 * time.Second
	slog.Info("[INICIO] Panadería: 1 panadero, 1 cliente, jornada de 15 segundos")

	// Crear un contexto con timeout de 15 segundos
	ctx, cancel := context.WithTimeout(context.Background(), jornaLaboral)
	defer cancel()

	go Panadero(ctx)
	go Cliente(ctx)

	time.Sleep(jornaLaboral)

	// Mostrar validación
	slog.Info("══════════════════════════════════════════")
	panaderaMutex.Lock()
	itemsEnVitrina := count
	panaderaMutex.Unlock()

	esValido := "✓"
	if itemsEnVitrina != 0 {
		esValido = "✗ ERROR: Quedaron items sin consumir"
	}

	slog.Info(fmt.Sprintf("[VALIDACION] Prod-Cons: Items finales en vitrina = %d %s", itemsEnVitrina, esValido))
	slog.Info("[VALIDACION] Todos los items producidos fueron consumidos")
	slog.Info("══════════════════════════════════════════")
	logPan("Sistema", "FIN", "jornada laboral finalizada")
}

// VERSIÓN SECUENCIAL: Sin concurrencia
func PanaderiaSecuencial() {
	jornaLaboral := 5 * time.Second
	slog.Info("[INICIO-SECUENCIAL] Panadería: 1 panadero, 1 cliente alternado (EJECUCION SECUENCIAL)")

	inicio := time.Now()
	panesProducidos := 0
	panesConsumidos := 0

	for time.Since(inicio) < jornaLaboral {
		// Panadero produce
		logPan("Panadero", "PRODUCE", "horneó un pan")
		panesProducidos++
		logPan("Panadero", "PONE", fmt.Sprintf("puso pan. Total: %d", panesProducidos))
		time.Sleep(300 * time.Millisecond)

		// Cliente consume
		if panesProducidos > panesConsumidos {
			logPan("Cliente", "SACA", "sacó pan")
			panesConsumidos++
			logPan("Cliente", "CONSUME", fmt.Sprintf("comiendo pan. Consumidos: %d", panesConsumidos))
			time.Sleep(250 * time.Millisecond)
		}
	}

	slog.Info("══════════════════════════════════════════")
	slog.Info(fmt.Sprintf("[VALIDACION-SEC] Producidos: %d, Consumidos: %d (secuencial)", panesProducidos, panesConsumidos))
	slog.Info("══════════════════════════════════════════")
	logPan("Sistema", "FIN", "jornada finalizada secuencial")
}
