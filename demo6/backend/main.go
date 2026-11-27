package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

//go:embed docs/swagger.yaml
var swaggerYAML []byte

type MessageResponse struct {
	Message string `json:"message"`
}

// @title Go Demo API
// @version 1.0
func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/message", getMessage)

	mux.HandleFunc("GET /swagger.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		_, _ = w.Write(swaggerYAML)
	})

	mux.Handle("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger.yaml"),
	))

	log.Println("Go 服务地址：http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}

// @Summary 获取后端消息
// @Produce json
// @Success 200 {object} MessageResponse
// @Router /api/message [get]
func getMessage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(MessageResponse{
		Message: "hello, 这里是go!",
	}); err != nil {
		log.Printf("返回消息失败: %v", err)
	}
}
