package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// RootHandler обрабатывает корневой эндпоинт "/" и возвращает HTML-форму
func RootHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

// UploadHandler обрабатывает эндпоинт "/upload" — загрузку файла из формы
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	// Парсим HTML-форму
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, fmt.Sprintf("parsing form error: %v", err), http.StatusInternalServerError)
		return
	}

	// Получаем файл из формы
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, fmt.Sprintf("file getting error: %v", err), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Читаем данные из файла
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, fmt.Sprintf("file reading error: %v", err), http.StatusInternalServerError)
		return
	}

	// Передаём данные в функцию автоопределения из пакета service
	result, err := service.AutoDetectAndConvert(string(data))
	if err != nil {
		http.Error(w, fmt.Sprintf("conversion error: %v", err), http.StatusInternalServerError)
		return
	}

	// Получаем расширение исходного файла перед созданием
	originalFileExt := filepath.Ext(header.Filename)
	if originalFileExt == "" {
		originalFileExt = ".txt"
	}

	// Получаем необработанное время
	timeStamp := time.Now().UTC().String()
	// Заменяем недопустимые символы на подчеркивания
	safeTimestamp := strings.ReplaceAll(timeStamp, ":", "-")
	safeTimestamp = strings.ReplaceAll(safeTimestamp, " ", "_")
	safeTimestamp = strings.ReplaceAll(safeTimestamp, "+", "_")

	// Формируем имя файла
	outputFileName := fmt.Sprintf("converted_%s%s", safeTimestamp, originalFileExt)

	// Создаем файл
	outputFile, err := os.Create(outputFileName)
	if err != nil {
		log.Printf("can not create file %s: %v", outputFileName, err)
		// Более детальное сообщение об ошибке
		http.Error(w, fmt.Sprintf("file creation error: %v", err), http.StatusInternalServerError)
		return
	}
	defer outputFile.Close()

	// Записываем результат конвертации в локальный файл
	_, err = outputFile.WriteString(result)
	if err != nil {
		log.Printf("writing to file error %s: %v", outputFileName, err)
		http.Error(w, fmt.Sprintf("writing to file error: %v", err), http.StatusInternalServerError)
		return
	}

	// Возвращаем результат конвертации клиенту
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]string{
		"message":  "Conversion successful!",
		"result":   result,
		"saved_to": outputFileName,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("JSON encoding error: %v", err)
	}
}
