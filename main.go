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