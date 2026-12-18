package main

import (
	"database/sql"
	"flag"
	"html/template"
	"log/slog"
	"mime"
	"net/http"
	"os"

	"signdict/internal/models"
	"signdict/internal/study"

	_ "github.com/go-sql-driver/mysql" // registers the MySQL driver
)


// application holds the things every handler needs.
type application struct {
	logger        *slog.Logger
	lists         *models.ListModel
	entries       *models.EntryModel
	progress      *models.ProgressModel
	scheduler     study.Scheduler // the study model (see internal/study)
	templateCache map[string]*template.Template
}

func main() {
	addr := flag.String("addr", ":4000", "HTTP network address")
	dsn := flag.String("dsn", "web:change-me@/signs?parseTime=true&charset=utf8mb4", "MySQL data source name")
	flag.Parse()

	// On Windows, Go reads content types from the registry, and some machines
	// list .css as text/plain, which makes browsers ignore the stylesheet.
	// Setting it here works the same on every machine.
	mime.AddExtensionType(".css", "text/css; charset=utf-8")
	mime.AddExtensionType(".js", "text/javascript; charset=utf-8")

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	db, err := openDB(*dsn)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.Close()

	templateCache, err := newTemplateCache()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	app := &application{
		logger:        logger,
		lists:         &models.ListModel{DB: db},
		entries:       &models.EntryModel{DB: db},
		progress:      &models.ProgressModel{DB: db},
		scheduler:     study.NewWeighted(), // to try another study model, change this one line
		templateCache: templateCache,
	}

	logger.Info("starting server", "addr", *addr)

	err = http.ListenAndServe(*addr, app.routes())
	logger.Error(err.Error())
	os.Exit(1)
}

// openDB creates the connection pool and checks that MySQL is reachable.
func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// sql.Open doesn't connect yet, so check the connection now.
	if err = db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}