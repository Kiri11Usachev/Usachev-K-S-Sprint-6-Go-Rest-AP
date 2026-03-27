package handlers

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func Index(w http.ResponseWriter, r *http.Request) {
	data, err := readIndexHTML()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err = w.Write(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func Upload(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	file, fileName, err := getUploadedFile(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	result, err := service.Convert(string(data))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	outputFile, err := os.Create(buildFileName(fileName))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer outputFile.Close()

	_, err = outputFile.WriteString(result)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err = w.Write([]byte(result))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func readIndexHTML() ([]byte, error) {
	paths := []string{
		"index.html",
		"../index.html",
	}

	var lastErr error

	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err == nil {
			return data, nil
		}
		lastErr = err
	}

	return nil, lastErr
}

func getUploadedFile(r *http.Request) (multipart.File, string, error) {
	if r.MultipartForm == nil || len(r.MultipartForm.File) == 0 {
		return nil, "", errors.New("file not found")
	}

	for _, files := range r.MultipartForm.File {
		if len(files) == 0 {
			continue
		}

		file, err := files[0].Open()
		if err != nil {
			return nil, "", err
		}

		return file, files[0].Filename, nil
	}

	return nil, "", errors.New("file not found")
}

func buildFileName(fileName string) string {
	ext := filepath.Ext(fileName)
	name := time.Now().UTC().String()
	name = strings.ReplaceAll(name, ":", "-")
	name = strings.ReplaceAll(name, " ", "_")

	return name + ext
}
