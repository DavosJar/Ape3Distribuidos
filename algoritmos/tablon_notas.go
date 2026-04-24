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

	slog.Info("[INICIO] Tablón de notas: prioridad escritores")

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ProcedimientoLector(&mutexLectores, semEscritor, ordenLlegada, &cantLectores)
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		ProcedimientoEscritor(semEscritor, ordenLlegada)
	}()

	wg.Wait()
	logTablon("Sistema", "FIN", "jornada finalizada")
}
func ProcedimientoLector(mutexLectores *sync.Mutex, semEscritor *MiSemaforo, ordenLlegada *MiSemaforo, cantLectores *int) {
	// Paso A
	logTablon("Lector", "ENTRADA", "llegó, verificando si hay profesor")
	ordenLlegada.Esperar()

	// Paso B
	mutexLectores.Lock()
	*cantLectores++
	logTablon("Lector", "ENTRADA", fmt.Sprintf("entró. Lectores activos: %d", *cantLectores))
	if *cantLectores == 1 {
		logTablon("Lector", "BLOQUEA", "soy el primero, bloqueando al escritor...")
		semEscritor.Esperar()
		logTablon("Lector", "BLOQUEADO", "escritor bloqueado")
	}
	mutexLectores.Unlock()

	// Paso C
	ordenLlegada.Senial()
	logTablon("Lector", "LIBERA", "liberó control de orden, otros lectores pueden pasar")

	LeerTablon()

	// Salida
	mutexLectores.Lock()
	*cantLectores--
	logTablon("Lector", "SALIDA", fmt.Sprintf("terminó de leer. Lectores activos: %d", *cantLectores))
	if *cantLectores == 0 {
		logTablon("Lector", "LIBERA", "soy el último, devolviendo llave al escritor")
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
