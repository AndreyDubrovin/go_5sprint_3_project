package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
	"golang.org/x/net/html"
)

func parseHtml(htmlFile string) string {
	f, err := os.Open(htmlFile)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	doc, err := html.Parse(f)
	if err != nil {
		log.Fatal(err)
	}

	// парсим HTML
	var fileInputName string // переменная файла
	var findForm func(*html.Node)
	findForm = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "form" {
			// Обходим дочерние узлы формы — ищем <input>
			var findInputs func(*html.Node)
			findInputs = func(c *html.Node) {
				if c.Type == html.ElementNode && c.Data == "input" {
					// Ищем атрибут name у <input>
					for _, attr := range c.Attr {
						if attr.Key == "name" && fileInputName == "" {
							fileInputName = attr.Val
							break // Выходим после первого найденного
						}
					}
				}
				// Рекурсивно обходим всех детей
				for child := c.FirstChild; child != nil; child = child.NextSibling {
					findInputs(child)
				}
			}
			// Запускаем поиск input внутри текущей формы
			for child := n.FirstChild; child != nil; child = child.NextSibling {
				findInputs(child)
			}
		}
		// Рекурсивно обходим всё дерево DOM
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findForm(c)
		}
	}
	// Запускаем обход с корневого узла
	findForm(doc)
	return fileInputName
}

func GetHtml(logger *log.Logger, res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	curDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	htmlFile := filepath.Join(curDir, "index.html")
	data, err := os.ReadFile(htmlFile)
	if err != nil {
		if os.IsNotExist(err) {
			logger.Printf("Файла index.html не существует: %v", err)
			http.Error(res, "Файла index.html не существует", http.StatusMethodNotAllowed)
		} else {
			logger.Printf("Ошибка при чтении файла index.html: %v", err)
			http.Error(res, "Ошибка при чтении файла index.html", http.StatusMethodNotAllowed)
		}
		return
	}
	res.Header().Set("Content-Type", "text/html; charset=utf-8")
	res.Write([]byte(data))
}

func UploadFile(logger *log.Logger, res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	curDir, err := os.Getwd()
	if err != nil {
		logger.Fatal(err)
	}
	htmlFile := filepath.Join(curDir, "index.html")
	fileInputName := parseHtml(htmlFile)
	file, _, err := req.FormFile(fileInputName)
	if err != nil {

		logger.Printf("Ошибка загрузки файла: %v", err)
		http.Error(res, "Файл не найден в запросе", http.StatusBadRequest)
		return
	}
	defer file.Close()
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		logger.Printf("Ошибка при чтении файла: %v", err)
		http.Error(res, "Ошибка при чтении файла", http.StatusInternalServerError)
		return
	}
	text := string(fileBytes)
	conversionText := service.ConversionText(text)
	now := time.Now().UTC()
	timestamp := now.Format("2006-01-02_15-04-05")
	filename := timestamp + ".txt"
	if err := os.WriteFile(filename, []byte(conversionText), 0755); err != nil {
		logger.Printf("Ошибка при записи в файл: %v", err)
		http.Error(res, "Ошибка при записи в файл", http.StatusInternalServerError)
		return
	}
	res.Write([]byte(conversionText))
}
