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

// Entry is one row of the dictionary..
type Entry struct {
	ID      int
	Sign    string
	Meaning string
}