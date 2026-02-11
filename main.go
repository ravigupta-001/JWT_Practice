package main

import (
	"fmt"
	"jwt_practice/controllers"
	"jwt_practice/initializers"

	"github.com/gin-gonic/gin"
)

func init() {
	initializers.Load_env_variables()
	initializers.ConnectDB()
	initializers.SyncDatabase()
}

func main() {
	fmt.Println("hello world")
	r := gin.Default()

	r.POST("/signup", controllers.Signup)
	r.POST("/login", controllers.Login)

	r.Run()
}
