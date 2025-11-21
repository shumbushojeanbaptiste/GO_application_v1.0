package controllers

import (
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/gorilla/mux"
    "github.com/shumbushojeanbaptiste/GO_application_v1.0/student-api/config"
    "github.com/shumbushojeanbaptiste/GO_application_v1.0/student-api/models"
    "github.com/shumbushojeanbaptiste/GO_application_v1.0/student-api/utils"
)

// Get all students
func GetStudents(w http.ResponseWriter, r *http.Request) {
    rows, err := config.DB.Query("SELECT id, name, email, age FROM students")
    if err != nil {
        utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }
    defer rows.Close()

    students := []models.Student{}
    for rows.Next() {
        var s models.Student
        rows.Scan(&s.ID, &s.Name, &s.Email, &s.Age)
        students = append(students, s)
    }

    utils.RespondWithJSON(w, http.StatusOK, students)
}

// Create a student
func CreateStudent(w http.ResponseWriter, r *http.Request) {
    var s models.Student
    json.NewDecoder(r.Body).Decode(&s)

    stmt, _ := config.DB.Prepare("INSERT INTO students(name,email,age) VALUES(?,?,?)")
    res, err := stmt.Exec(s.Name, s.Email, s.Age)
    if err != nil {
        utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }

    id, _ := res.LastInsertId()
    s.ID = int(id)
    utils.RespondWithJSON(w, http.StatusCreated, s)
}

// Get student by ID
func GetStudent(w http.ResponseWriter, r *http.Request) {
    params := mux.Vars(r)
    id := params["id"]

    var s models.Student
    err := config.DB.QueryRow("SELECT id, name, email, age FROM students WHERE id=?", id).Scan(&s.ID, &s.Name, &s.Email, &s.Age)
    if err != nil {
        utils.RespondWithError(w, http.StatusNotFound, "Student not found")
        return
    }

    utils.RespondWithJSON(w, http.StatusOK, s)
}

// Update student
func UpdateStudent(w http.ResponseWriter, r *http.Request) {
    params := mux.Vars(r)
    id := params["id"]

    var s models.Student
    json.NewDecoder(r.Body).Decode(&s)

    stmt, _ := config.DB.Prepare("UPDATE students SET name=?, email=?, age=? WHERE id=?")
    _, err := stmt.Exec(s.Name, s.Email, s.Age, id)
    if err != nil {
        utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }

    s.ID, _ = strconv.Atoi(id)
    utils.RespondWithJSON(w, http.StatusOK, s)
}

// Delete student
func DeleteStudent(w http.ResponseWriter, r *http.Request) {
    params := mux.Vars(r)
    id := params["id"]

    stmt, _ := config.DB.Prepare("DELETE FROM students WHERE id=?")
    _, err := stmt.Exec(id)
    if err != nil {
        utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }

    utils.RespondWithJSON(w, http.StatusOK, map[string]string{"message": "Deleted successfully"})
}
