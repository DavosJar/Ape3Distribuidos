package algoritmos

/*ALGORITMO TablonNotas
VARIABLES
entero cant_lectores <- 0
mutex mutex_lectores <- 1
semaforo sem_escritor <- 1
PROCEDIMIENTO Lector()
// --- SECCIÓN DE ENTRADA ---
BLOQUEAR(mutex_lectores)
cant_lectores <- cant_lectores + 1
SI cant_lectores == 1 ENTONCES
ESPERAR(sem_escritor) // Si soy el primero, pido la llave
FIN SI
DESBLOQUEAR(mutex_lectores)
Leer_Tablon() // SECCIÓN CRÍTICA (Compartida entre lectores)
// --- SECCIÓN DE SALIDA ---
BLOQUEAR(mutex_lectores)
cant_lectores <- cant_lectores - 1
SI cant_lectores == 0 ENTONCES
SEÑAL(sem_escritor) // Si soy el último, devuelvo la llave
FIN SIFEIRNNR - Carrera de
Computación
DESBLOQUEAR(mutex_lectores)
FIN PROCEDIMIENTO
PROCEDIMIENTO Escritor()
ESPERAR(sem_escritor) // El escritor siempre pide la llave exclusiva
Escribir_Tablon() // SECCIÓN CRÍTICA (Exclusiva)
SEÑAL(sem_escritor)
FIN PROCEDIMIE*/
import (
	"fmt"
	"log/slog"
	"sync"
	"time"
)

var (
	tablonInicio time.Time
	tablonMutex  sync.Mutex
)

func logTablon(actor string, accion string, evento string) {
	mensaje := fmt.Sprintf("[%s] %s: %s", accion, actor, evento)
	slog.Info(mensaje)
}

func TablonNotas() {
	tablonInicio = time.Now()
	cantLectores := 0
	var mutexLectores sync.Mutex
	semEscritor := NewMiSemaforo(1)
	ordenLlegada := NewMiSemaforo(1)
	var wg sync.WaitGroup

	slog.Info("[INICIO] Tablón de notas: 5 lectores, 1 escritor, prioridad a escritor")
	slog.Info("[INFO] Patrón esperado: Lectores comparten acceso, Escritor tiene acceso exclusivo")

	// 5 Lectores
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ProcedimientoLector(id, &mutexLectores, semEscritor, ordenLlegada, &cantLectores)
		}(i)
	}

	// 1 Escritor
	wg.Add(1)
	go func() {
		defer wg.Done()
		ProcedimientoEscritor(semEscritor, ordenLlegada)
	}()

	wg.Wait()

	slog.Info("══════════════════════════════════════════")
	slog.Info("[VALIDACION] Lect-Esc: Lectores comparten acceso concurrente")
	slog.Info("[VALIDACION] Escritor tiene acceso exclusivo")

	slog.Info("══════════════════════════════════════════")
	logTablon("Sistema", "FIN", "jornada finalizada")
}

// VERSIÓN SECUENCIAL: Sin concurrencia
func TablonNotasSecuencial() {
	slog.Info("[INICIO-SECUENCIAL] Tablón de notas: 5 lectores, 1 escritor (EJECUCION SECUENCIAL)")

	// Simular 5 lectores secuenciales
	for i := 1; i <= 5; i++ {
		logTablon(fmt.Sprintf("Lector-%d", i), "ENTRADA", "llegó")
		LeerTablon()
		logTablon(fmt.Sprintf("Lector-%d", i), "SALIDA", "terminó de leer")
	}

	// Escritor
	logTablon("Escritor", "ENTRADA", "llegó")
	EscribirTablon()
	logTablon("Escritor", "SALIDA", "terminó de escribir")

	slog.Info("══════════════════════════════════════════")
	slog.Info("[VALIDACION-SEC] Patrón secuencial: Lectores uno por uno, luego escritor")
	slog.Info("══════════════════════════════════════════")
	logTablon("Sistema", "FIN", "jornada finalizada secuencial")
}
func ProcedimientoLector(id int, mutexLectores *sync.Mutex, semEscritor *MiSemaforo, ordenLlegada *MiSemaforo, cantLectores *int) {
	// Paso A
	logTablon(fmt.Sprintf("Lector-%d", id), "ENTRADA", "llegó, verificando si hay profesor")
	ordenLlegada.Esperar()

	// Paso B
	mutexLectores.Lock()
	*cantLectores++
	logTablon(fmt.Sprintf("Lector-%d", id), "ENTRADA", fmt.Sprintf("entró. Lectores activos: %d", *cantLectores))

	if *cantLectores == 1 {
		logTablon(fmt.Sprintf("Lector-%d", id), "SOLICITA", "soy el primero, solicito la llave...")
		semEscritor.Esperar()
		logTablon(fmt.Sprintf("Lector-%d", id), "OBTIENE", "obtuve la llave, escritor bloqueado")
	}
	mutexLectores.Unlock()

	// Paso C
	ordenLlegada.Senial()
	logTablon(fmt.Sprintf("Lector-%d", id), "LIBERA", "liberó control de orden, otros lectores pueden pasar")

	LeerTablon()

	// Salida
	mutexLectores.Lock()
	*cantLectores--
	logTablon(fmt.Sprintf("Lector-%d", id), "SALIDA", fmt.Sprintf("terminó de leer. Lectores activos: %d", *cantLectores))
	if *cantLectores == 0 {
		logTablon(fmt.Sprintf("Lector-%d", id), "LIBERA", "soy el último, devolviendo llave al escritor")
		semEscritor.Senial()
	}
	mutexLectores.Unlock()
}

func ProcedimientoEscritor(semEscritor *MiSemaforo, ordenLlegada *MiSemaforo) {
	// Paso D
	logTablon("Escritor", "ENTRADA", "llegó, tomando control de orden (nuevos lectores se bloquean)...")
	ordenLlegada.Esperar()
	logTablon("Escritor", "BLOQUEA", "control tomado, ningún lector nuevo puede entrar")

	// Paso E
	logTablon("Escritor", "ESPERA", "esperando que lectores actuales terminen...")
	semEscritor.Esperar()
	logTablon("Escritor", "ACCESO", "acceso exclusivo obtenido")

	// Paso F
	ordenLlegada.Senial()
	logTablon("Escritor", "LIBERA", "liberó control de orden para otros escritores")

	EscribirTablon() //sección crítica exclusiva

	logTablon("Escritor", "SALIDA", "terminó de escribir, liberando tablón")
	semEscritor.Senial()
}

func LeerTablon() {
	logTablon("Lector", "LEE", "leyendo el tablón...")
	time.Sleep(500 * time.Millisecond)
}

func EscribirTablon() {
	logTablon("Escritor", "ESCRIBE", "escribiendo en el tablón...")
	time.Sleep(800 * time.Millisecond)
}
