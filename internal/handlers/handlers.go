package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// IndexHandler возвращает HTML из файла index.html
func IndexHandler(res http.ResponseWriter, req *http.Request) {
	http.ServeFile(res, req, "index.html")
}

// UploadHandler обрабатывает загрузку файла, конвертирует содержимое и возвращает результат
func UploadHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// парсим форму
	if err := req.ParseMultipartForm(10 << 20); err != nil {
		http.Error(res, "failed to parse form", http.StatusInternalServerError)
		return
	}

	// получаем файл из формы
	file, header, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, "failed to get file from form", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// читаем данные из файла
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(res, "failed to read file", http.StatusInternalServerError)
		return
	}

	// конвертируем данные
	result, err := service.Convert(string(data))
	if err != nil {
		http.Error(res, "failed to convert data: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// генерируем имя выходного файла: время + расширение оригинального файла
	outputFileName := time.Now().UTC().Format("2006-01-02T15-04-05Z") + filepath.Ext(header.Filename)

	// записываем результат в локальный файл
	if err := os.WriteFile(outputFileName, []byte(result), 0644); err != nil {
		http.Error(res, "failed to write output file", http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	res.Write([]byte(result))
}
