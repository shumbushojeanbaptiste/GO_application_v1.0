package main

import (
    "fmt"
    "log"
    "net/http"

    "github.com/shumbushojeanbaptiste/GO_application_v1.0/student-api/config"
    "github.com/shumbushojeanbaptiste/GO_application_v1.0/student-api/routes"
)

func main() {
    config.Connect()
    r := routes.RegisterRoutes()

    fmt.Println("Server running on port 8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}
