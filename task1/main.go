package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/mux"
)

func main() {
	r := gin.Default()
	r.GET("/", func(c *gin.Context) { c.String(200, "hello from gin") })

	router := mux.NewRouter()
	_ = router // пусть будет задействован, чтобы зависимость считалась прямой

	fmt.Println("Deps ready")
	_ = r
}
