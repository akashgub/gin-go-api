//*****************//
// What is GIN
// How to use/install GIN.
// GIN basics
// Routhing with GIN i.e. GET and POST
// Handle query string with GIN
// Handle Url parameters with GIN

//*************//
// Custom HTTP configuration with GIN
// Route Grouping in GIN
// Using Basic Auth functionality with GIN

//*****************//
//What is a middleware in go
// How to use Middleware in go
// Different ways to write middleware function in go and why.
// Apply Middleware to routes, routes group and whole application at once.

//***************//
// Loggin in GIN
// How default loggin works in GIN
// Define fommat for the log of routes in GIN
// Write logs to file in GIN
// Controlling log output colouring in console with GIN
// Logging in JSON format in GIN. (Real work situation)

package main

import (
	"gin-go-api/logger"
	"io"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/mattn/go-colorable"
)

func main() {
	router := gin.Default()

	// [GIN-debug] GET    /getData                  --> main.getData (3 handlers)
	// endpoint formatted information GET /getData main.getData 3

	gin.DebugPrintRouteFunc = func(httpMethod, absolutePath, handlerName string, nuHandlers int) {
		log.Printf("endpoint formatted information %v %v %v %v\n", httpMethod, absolutePath, handlerName, nuHandlers)
	}

	gin.ForceConsoleColor()
	gin.DefaultWriter = colorable.NewColorableStdout()

	f, _ := os.Create("ginLoggin.log")
	gin.DefaultWriter = io.MultiWriter(f, os.Stdout)

	router.Use(gin.LoggerWithFormatter(logger.FormatLoags))

	router.GET("/getData", getData)
	router.Run()
}

func getData(c *gin.Context) {
	c.JSON(200, gin.H{
		"data": "Hi I am GetData Method",
	})
}
