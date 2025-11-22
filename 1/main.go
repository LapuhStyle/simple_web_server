package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Note struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
}

var (
	notes  = make(map[int]Note)
	nextID = 1
)

func main() {
	http.HandleFunc("/notes/", notesHandler)
	fmt.Println("Сервер запущен на localhost:8082")
	log.Fatal(http.ListenAndServe("localhost:8082", nil))
}

func notesHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if !strings.HasPrefix(path, "/notes/") {
		http.Error(w, "Неверный путь", http.StatusNotFound)
		return
	}
	id := strings.TrimPrefix(path, "/notes/")
	if r.Method == http.MethodPost && id == "" {
		handlePost(w, r)
		return
	} else if id == "" && r.Method == http.MethodGet {
		sendJSON(w, notes)
		//http.Error(w, "ID не указан", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		handleGet(w, r, id)
	// case http.MethodPost:
	// 	handlePost(w, r, id)
	case http.MethodPut:
		handlePut(w, r, id)
	case http.MethodDelete:
		handleDelete(w, r, id)
	default:
		http.Error(w, "Данный метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	//http.Error(w, "Не найдено", http.StatusNotFound)
}

func sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	if err := encoder.Encode(data); err != nil {
		http.Error(w, "Ошибка кодирования", http.StatusInternalServerError)
	}
}

func readJSON(r *http.Request, dest interface{}) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	return decoder.Decode(dest)
}

func handleGet(w http.ResponseWriter, r *http.Request, id string) {
	idNote, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Неверный формат ID", http.StatusBadRequest)
		return
	}
	note, exists := notes[idNote]
	if !exists {
		http.Error(w, "Заметка не найдена", http.StatusNotFound)
		return
	}
	sendJSON(w, note)
	fmt.Fprint(w, "Заметка:\n")
}

func handlePost(w http.ResponseWriter, r *http.Request) {
	var note Note
	if err := readJSON(r, &note); err != nil {
		http.Error(w, "Ошибка декодирования JSON (Post)", http.StatusBadRequest)
		return
	}
	if note.Content == "" {
		http.Error(w, "Напишите заметку", http.StatusBadRequest)
		return
	}
	note.ID = nextID
	nextID++

	notes[note.ID] = note
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "Заметка %d создана", note.ID)
	//sendJSON(w, note)
}

func handlePut(w http.ResponseWriter, r *http.Request, id string) {
	idNote, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Неверный формат ID", http.StatusBadRequest)
		return
	}

	_, exists := notes[idNote]
	if !exists {
		http.Error(w, "Заметка не найдена", http.StatusNotFound)
		return
	}

	var updNote Note
	if err := readJSON(r, &updNote); err != nil {
		http.Error(w, "Ошибка декодирования JSON (Put)", http.StatusBadRequest)
		return
	}
	updNote.ID = idNote
	notes[idNote] = updNote
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Заметка %d обновлена", idNote)
}

func handleDelete(w http.ResponseWriter, r *http.Request, id string) {
	idNote, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Неверный формат ID", http.StatusBadRequest)
		return
	}
	_, exists := notes[idNote]
	if !exists {
		http.Error(w, "Заметки не существует", http.StatusNotFound)
		return
	}

	delete(notes, idNote)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Заметка %d удалена", idNote)
}
