// Пакет handlers содержит HTTP-обработчики для работы с формой и загрузкой файлов.
package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// IndexHandler возвращает HTML-форму из файла index для корневого эндпоинта.
func IndexHandler(logger *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		htmlContent, err := os.ReadFile("index.html")
		if err != nil {
			logger.Printf("error reading index.html: %v", err)
			http.Error(w, "error loading page", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(htmlContent)
	}
}

// UploadHandler обрабатывает загрузку файла, автоматически определяет текст или код морзе
// Затем конвертирует.
func UploadHandler(logger *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			logger.Printf("error parsing form: %v", err)
			http.Error(w, "error parsing form", http.StatusInternalServerError)
			return
		}

		file, header, err := r.FormFile("myFile")
		if err != nil {
			logger.Printf("error retrieving file: %v", err)
			http.Error(w, "error retrieving file", http.StatusInternalServerError)
			return
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			logger.Printf("error reading file: %v", err)
			http.Error(w, "error reading file", http.StatusInternalServerError)
			return
		}

		result, err := service.DetectPattern(string(data))
		if err != nil {
			logger.Printf("error converting data: %v", err)
			http.Error(w, "error converting data", http.StatusInternalServerError)
			return
		}

		ext := filepath.Ext(header.Filename)
		filename := time.Now().UTC().Format("2006-01-02_15-04-05") + ext

		outputFile, err := os.Create(filename)
		if err != nil {
			logger.Printf("error creating output file: %v", err)
			http.Error(w, "error creating output file", http.StatusInternalServerError)
			return
		}
		defer outputFile.Close()

		_, err = outputFile.WriteString(result)
		if err != nil {
			logger.Printf("error writing to file: %v", err)
			http.Error(w, "error writing to file", http.StatusInternalServerError)
			return
		}

		logger.Printf("successfully processed file: %s", filename)

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, result)
	}
}
