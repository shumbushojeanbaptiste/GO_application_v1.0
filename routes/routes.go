package routes

import (
    "github.com/gorilla/mux"
    "github.com/shumbushojeanbaptiste/GO_application_v1.0/student-api/controllers"
)

func RegisterRoutes() *mux.Router {
    r := mux.NewRouter()
    r.HandleFunc("/students", controllers.GetStudents).Methods("GET")
    r.HandleFunc("/students/{id}", controllers.GetStudent).Methods("GET")
    r.HandleFunc("/students", controllers.CreateStudent).Methods("POST")
    r.HandleFunc("/students/{id}", controllers.UpdateStudent).Methods("PUT")
    r.HandleFunc("/students/{id}", controllers.DeleteStudent).Methods("DELETE")
    return r
}
