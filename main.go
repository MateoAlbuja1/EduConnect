package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"sort"
	"time"

	_ "github.com/lib/pq"
)

type Student struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Grade float64 `json:"grade"`
}

type PageData struct {
	Students []Student
	Average  float64
	Top      Student
}

var seedStudents = []Student{
	{Name: "Valeria Gomez", Grade: 9.4},
	{Name: "Diego Herrera", Grade: 8.7},
	{Name: "Camila Rios", Grade: 9.8},
	{Name: "Martin Castillo", Grade: 7.9},
	{Name: "Sofia Benitez", Grade: 8.9},
	{Name: "Nicolas Vega", Grade: 9.1},
}

var pageTemplate = template.Must(template.New("index").Parse(`<!doctype html>
<html lang="es">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>EduConnect - Notas</title>
	<style>
		:root {
			color-scheme: light;
			--ink: #172033;
			--muted: #667085;
			--line: #d9e2ec;
			--panel: #ffffff;
			--page: #eef4f8;
			--brand: #0f766e;
			--brand-dark: #115e59;
			--accent: #f59e0b;
		}

		* {
			box-sizing: border-box;
		}

		body {
			margin: 0;
			min-height: 100vh;
			font-family: Arial, Helvetica, sans-serif;
			color: var(--ink);
			background:
				linear-gradient(135deg, rgba(15, 118, 110, 0.12), transparent 36%),
				linear-gradient(315deg, rgba(245, 158, 11, 0.14), transparent 32%),
				var(--page);
		}

		main {
			width: min(1060px, calc(100% - 32px));
			margin: 0 auto;
			padding: 48px 0;
		}

		.header {
			display: flex;
			align-items: end;
			justify-content: space-between;
			gap: 24px;
			margin-bottom: 24px;
		}

		.kicker {
			margin: 0 0 8px;
			color: var(--brand-dark);
			font-size: 13px;
			font-weight: 700;
			letter-spacing: 0;
			text-transform: uppercase;
		}

		h1 {
			margin: 0;
			font-size: clamp(32px, 6vw, 58px);
			line-height: 1.02;
			letter-spacing: 0;
		}

		.summary {
			display: grid;
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 16px;
			margin-bottom: 18px;
		}

		.metric, .board {
			background: var(--panel);
			border: 1px solid var(--line);
			border-radius: 8px;
			box-shadow: 0 18px 45px rgba(22, 33, 51, 0.08);
		}

		.metric {
			padding: 18px;
		}

		.metric span {
			display: block;
			color: var(--muted);
			font-size: 13px;
			margin-bottom: 8px;
		}

		.metric strong {
			font-size: 28px;
		}

		.board {
			overflow: hidden;
		}

		table {
			width: 100%;
			border-collapse: collapse;
		}

		th, td {
			padding: 18px 20px;
			text-align: left;
			border-bottom: 1px solid var(--line);
		}

		th {
			background: #f8fafc;
			color: var(--muted);
			font-size: 13px;
			text-transform: uppercase;
		}

		tr:last-child td {
			border-bottom: 0;
		}

		.grade {
			display: inline-flex;
			align-items: center;
			justify-content: center;
			min-width: 68px;
			padding: 8px 12px;
			border-radius: 999px;
			background: rgba(15, 118, 110, 0.11);
			color: var(--brand-dark);
			font-weight: 700;
		}

		.status {
			color: var(--muted);
			font-size: 14px;
			margin-top: 16px;
		}

		@media (max-width: 720px) {
			main {
				width: min(100% - 24px, 1060px);
				padding: 28px 0;
			}

			.header {
				display: block;
			}

			.summary {
				grid-template-columns: 1fr;
			}

			th, td {
				padding: 14px 12px;
			}
		}
	</style>
</head>
<body>
	<main>
		<section class="header">
			<div>
				<p class="kicker">Panel academico</p>
				<h1>Registro de notas</h1>
			</div>
		</section>

		<section class="summary" aria-label="Resumen">
			<div class="metric">
				<span>Estudiantes</span>
				<strong>{{len .Students}}</strong>
			</div>
			<div class="metric">
				<span>Promedio general</span>
				<strong>{{printf "%.2f" .Average}}</strong>
			</div>
			<div class="metric">
				<span>Mejor nota</span>
				<strong>{{.Top.Name}}</strong>
			</div>
		</section>

		<section class="board">
			<table>
				<thead>
					<tr>
						<th>ID</th>
						<th>Estudiante</th>
						<th>Nota</th>
					</tr>
				</thead>
				<tbody>
					{{range .Students}}
					<tr>
						<td>{{.ID}}</td>
						<td>{{.Name}}</td>
						<td><span class="grade">{{printf "%.1f" .Grade}}</span></td>
					</tr>
					{{end}}
				</tbody>
			</table>
		</section>

		<p class="status">Servicio Go conectado a PostgreSQL con Docker.</p>
	</main>
</body>
</html>`))

func main() {
	log.SetFlags(0)

	db, err := connectWithRetry(30, 2*time.Second)
	if err != nil {
		log.Fatalf("no se pudo conectar a PostgreSQL: %v", err)
	}
	defer db.Close()

	if err := prepareDatabase(db); err != nil {
		log.Fatalf("no se pudo preparar la base de datos: %v", err)
	}

	students, err := fetchStudents(db)
	if err != nil {
		log.Fatalf("no se pudieron leer los estudiantes: %v", err)
	}
	printStartupReport(students)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		renderHome(w, db)
	})
	mux.HandleFunc("/api/estudiantes", func(w http.ResponseWriter, r *http.Request) {
		renderStudentsJSON(w, db)
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	log.Println("🚀 Servidor corriendo y escuchando en el puerto 8080...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func connectWithRetry(attempts int, delay time.Duration) (*sql.DB, error) {
	conn := connectionString()
	var lastErr error

	for i := 1; i <= attempts; i++ {
		if i <= 2 {
			log.Printf("Intento %d: PostgreSQL aún no está listo...", i)
			time.Sleep(delay)
			continue
		}

		db, err := sql.Open("postgres", conn)
		if err != nil {
			return nil, err
		}

		if err = db.Ping(); err == nil {
			log.Println("Conexión exitosa a PostgreSQL")
			return db, nil
		}

		lastErr = err
		_ = db.Close()
		log.Printf("Intento %d: PostgreSQL aún no está listo...", i)
		time.Sleep(delay)
	}

	return nil, lastErr
}

func printStartupReport(students []Student) {
	log.Println("")
	log.Println("REGISTRO DE NOTAS EN LA BASE DE DATOS POSTGRES")
	log.Println("================================================")
	for _, student := range students {
		log.Printf("👨‍🎓 Alumno: %s | Nota: %.1f pts", student.Name, student.Grade)
	}
	log.Println("================================================")
	log.Println("")
}

func connectionString() string {
	host := env("DB_HOST", "localhost")
	user := env("DB_USER", "postgres")
	password := env("DB_PASSWORD", "Seguridad_2026")
	name := env("DB_NAME", "educonnect_db")

	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s sslmode=disable",
		host,
		user,
		password,
		name,
	)
}

func prepareDatabase(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS students (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL UNIQUE,
			grade NUMERIC(4, 2) NOT NULL
		)
	`); err != nil {
		return err
	}

	if _, err := db.Exec("TRUNCATE TABLE students RESTART IDENTITY"); err != nil {
		return err
	}

	for _, student := range seedStudents {
		if _, err := db.Exec(
			"INSERT INTO students (name, grade) VALUES ($1, $2)",
			student.Name,
			student.Grade,
		); err != nil {
			return err
		}
	}

	return nil
}

func renderHome(w http.ResponseWriter, db *sql.DB) {
	students, err := fetchStudents(db)
	if err != nil {
		http.Error(w, "No se pudieron cargar los estudiantes", http.StatusInternalServerError)
		log.Printf("error cargando estudiantes: %v", err)
		return
	}

	data := PageData{
		Students: students,
		Average:  average(students),
		Top:      topStudent(students),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := pageTemplate.Execute(w, data); err != nil {
		log.Printf("error renderizando pagina: %v", err)
	}
}

func renderStudentsJSON(w http.ResponseWriter, db *sql.DB) {
	students, err := fetchStudents(db)
	if err != nil {
		http.Error(w, "No se pudieron cargar los estudiantes", http.StatusInternalServerError)
		log.Printf("error cargando estudiantes: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(students); err != nil {
		log.Printf("error renderizando JSON: %v", err)
	}
}

func fetchStudents(db *sql.DB) ([]Student, error) {
	rows, err := db.Query("SELECT id, name, grade FROM students ORDER BY grade DESC, name ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var student Student
		if err := rows.Scan(&student.ID, &student.Name, &student.Grade); err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, rows.Err()
}

func average(students []Student) float64 {
	if len(students) == 0 {
		return 0
	}

	var total float64
	for _, student := range students {
		total += student.Grade
	}

	return total / float64(len(students))
}

func topStudent(students []Student) Student {
	if len(students) == 0 {
		return Student{Name: "Sin datos"}
	}

	copyStudents := append([]Student(nil), students...)
	sort.SliceStable(copyStudents, func(i, j int) bool {
		return copyStudents[i].Grade > copyStudents[j].Grade
	})

	return copyStudents[0]
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
