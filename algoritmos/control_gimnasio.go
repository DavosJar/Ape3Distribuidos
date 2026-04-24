package algoritmos

import (
	"fmt"
	"log/slog"
	"math/rand"
	"sync"
	"time"
)

var gimnaInicio time.Time
var gimnaMutex sync.Mutex

func logGimn(persona int, accion string, evento string) {
	mensaje := fmt.Sprintf("[%s] Persona %d: %s", accion, persona, evento)
	slog.Info(mensaje)
}

/*ALGORITMO ControlGimnasio
CLASE MiSemaforo
VARIABLES
contador: ENTERO
cerrojo: MUTEX
cola_espera: CONDICION
CONSTRUCTOR(valor)
contador <- valor
METODO Esperar()FEIRNNR - Carrera de
Computación
BLOQUEAR(cerrojo)
MIENTRAS contador == 0 HACER
ESPERAR_CONDICION(cola_espera, cerrojo)
FIN MIENTRAS
contador <- contador - 1
DESBLOQUEAR(cerrojo)
FIN METODO
METODO Senial()
BLOQUEAR(cerrojo)
contador <- contador + 1
NOTIFICAR(cola_espera)
DESBLOQUEAR(cerrojo)
FIN METODO
FIN CLASE*/

type MiSemaforo struct {
	Contador   int
	Cerrojo    sync.Mutex
	ColaEspera *sync.Cond
}

func NewMiSemaforo(valor int) *MiSemaforo {
	sem := &MiSemaforo{
		Contador: valor,
	}
	sem.ColaEspera = sync.NewCond(&sem.Cerrojo)
	return sem
}

func (s *MiSemaforo) Esperar() bool {
	s.Cerrojo.Lock()
	espero := false
	for s.Contador == 0 {
		espero = true
		s.ColaEspera.Wait()
	}
	s.Contador--
	s.Cerrojo.Unlock()
	return espero
}

func (s *MiSemaforo) Senial() {
	s.Cerrojo.Lock()
	s.Contador++
	s.ColaEspera.Signal()
	s.Cerrojo.Unlock()
}

func (s *MiSemaforo) GetContador() int {
	s.Cerrojo.Lock()
	defer s.Cerrojo.Unlock()
	return s.Contador
}

// ALGORITMO ControlGimnasio
func ControlGimnasio() {
	gimnaInicio = time.Now()
	maquinas := NewMiSemaforo(3)
	const totalPersonas = 10
	const MAX_PERMITIDO = 3
	var wg sync.WaitGroup
	var maxUsadas sync.Mutex
	var maxUsadasValue int = 0

	slog.Info("[INICIO] Control gimnasio: 10 personas, 3 máquinas disponibles")

	for i := 1; i <= totalPersonas; i++ {
		if i > 1 {
			tiempoLlegada := time.Duration(rand.Intn(700)+300) * time.Millisecond
			time.Sleep(tiempoLlegada)
		}

		wg.Add(1)
		go func(persona int) {
			defer wg.Done()

			disponibles := maquinas.GetContador()
			if disponibles == 0 {
				logGimn(persona, "ESPERA", fmt.Sprintf("quiere usar una máquina pero no hay disponibles [máquinas disponibles: %d], espera...", disponibles))
			} else {
				logGimn(persona, "ENTRADA", fmt.Sprintf("llega al gimnasio [máquinas disponibles: %d]", disponibles))
			}

			if maquinas.Esperar() {
				logGimn(persona, "ENTRADA", fmt.Sprintf("deja de esperar, [máquinas disponibles: %d]", maquinas.GetContador()))
			}

			// Calcular máquinas en uso
			usadas := MAX_PERMITIDO - maquinas.GetContador()

			// Actualizar máximo
			maxUsadas.Lock()
			if usadas > maxUsadasValue {
				maxUsadasValue = usadas
			}
			maxUsadas.Unlock()

			logGimn(persona, "INICIA", fmt.Sprintf("empieza a usar una máquina [máquinas disponibles: %d, en uso: %d]", maquinas.GetContador(), usadas))
			tiempo := time.Duration(rand.Intn(8)+3) * time.Second
			time.Sleep(tiempo)

			logGimn(persona, "SALIDA", "termina de usar la máquina")
			maquinas.Senial()

			disponibles = maquinas.GetContador()
			logGimn(persona, "ESTADO", fmt.Sprintf("máquinas disponibles: %d", disponibles))
		}(i)
	}

	wg.Wait()

	// Mostrar validación
	slog.Info("══════════════════════════════════════════")
	slog.Info(fmt.Sprintf("[VALIDACION] Semáforos: resources_in_use máximo = %d", maxUsadasValue))

	esValido := "✓"
	if maxUsadasValue > MAX_PERMITIDO {
		esValido = "✗ ERROR: Superó límite permitido"
	}

	slog.Info(fmt.Sprintf("[VALIDACION] Límite permitido: %d %s", MAX_PERMITIDO, esValido))
	slog.Info("══════════════════════════════════════════")
	slog.Info("[FIN] Control gimnasio finalizado")
}

// VERSIÓN SECUENCIAL: Sin concurrencia
func ControlGimnasioSecuencial() {
	const MAX_MAQUINAS = 3
	const totalPersonas = 10
	var maquinasDisponibles = MAX_MAQUINAS
	var maxUsadas = 0

	slog.Info("[INICIO-SECUENCIAL] Control gimnasio: 10 personas, 3 máquinas (EJECUCION SECUENCIAL)")

	for persona := 1; persona <= totalPersonas; persona++ {
		logGimn(persona, "ENTRADA", fmt.Sprintf("llega al gimnasio [máquinas disponibles: %d]", maquinasDisponibles))

		// Esperar máquina
		if maquinasDisponibles == 0 {
			logGimn(persona, "ESPERA", "no hay máquinas, esperando...")
			maquinasDisponibles = 1
			logGimn(persona, "ENTRADA", "máquina disponible")
		}

		maquinasDisponibles--
		usadas := MAX_MAQUINAS - maquinasDisponibles
		if usadas > maxUsadas {
			maxUsadas = usadas
		}

		logGimn(persona, "INICIA", fmt.Sprintf("empieza a usar máquina [en uso: %d]", usadas))
		time.Sleep(1 * time.Second) // Simulación más rápida

		logGimn(persona, "SALIDA", "termina de usar la máquina")
		maquinasDisponibles++
	}

	slog.Info("══════════════════════════════════════════")
	slog.Info(fmt.Sprintf("[VALIDACION-SEC] Máximo en uso = %d (secuencial)", maxUsadas))
	slog.Info("══════════════════════════════════════════")
	slog.Info("[FIN-SECUENCIAL] Control gimnasio finalizado")
}
