🚀 Gin Custom Logging Example (Go)

This project demonstrates how to use Gin Web Framework with custom logging, colored console output, route formatting, and writing logs to a file.
It includes:

Custom route formatting

Force console coloring

Writing logs to both console and file

Custom log formatting using middleware

Simple GET endpoint

🚀 Gin Web Framework – Complete Guide (README)

This document covers everything you need to understand and use the Gin Web Framework in Go, including routing, middleware, logging, query parameters, URL parameters, route groups, basic auth, and custom logging.

📌 Table of Contents

What is Gin

How to Install & Use Gin

Gin Basics

Routing (GET, POST)

Handling Query Strings

Handling URL Parameters

Custom HTTP Configuration

Route Grouping

Basic Authentication

Middleware in Go

Types of Middleware & Why They Are Used

Applying Middleware to Routes, Groups, and Whole App

Logging in Gin

Default Logging System

Custom Log Format

Writing Logs to File

Controlling Log Output Coloring

JSON Logging (Real-world Example)

1️⃣ What is Gin?

Gin is a fast, lightweight, and minimalistic HTTP web framework written in Golang.
It is used to build REST APIs quickly and efficiently.

Key advantages:

Very fast

Easy routing

Built-in middleware

JSON handling

Logging & recovery

Production-ready

2️⃣ How to Install & Use Gin

Install Gin:

go get github.com/gin-gonic/gin


Use Gin in your project:

import "github.com/gin-gonic/gin"


Create a Gin server:

router := gin.Default()
router.Run(":8080")

3️⃣ Gin Basics

Basic structure:

package main

import "github.com/gin-gonic/gin"

func main() {
    router := gin.Default()

    router.GET("/", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Hello Gin"})
    })

    router.Run(":8080")
}

4️⃣ Routing in Gin (GET & POST)
GET Route
router.GET("/hello", func(c *gin.Context) {
    c.JSON(200, gin.H{"msg": "GET request"})
})

POST Route
router.POST("/submit", func(c *gin.Context) {
    c.JSON(200, gin.H{"msg": "POST received"})
})

5️⃣ Handle Query Strings

URL example:

/search?name=akash&age=24


Code:

router.GET("/search", func(c *gin.Context) {
    name := c.Query("name")
    age := c.Query("age")

    c.JSON(200, gin.H{
        "name": name,
        "age":  age,
    })
})

6️⃣ Handle URL Parameters

URL example:

/user/10


Code:

router.GET("/user/:id", func(c *gin.Context) {
    id := c.Param("id")
    c.JSON(200, gin.H{"user_id": id})
})

7️⃣ Custom HTTP Configuration with Gin

Example:

router := gin.New()
router.Use(gin.Logger(), gin.Recovery())


Disable console color:

gin.DisableConsoleColor()


Set custom writer:

gin.DefaultWriter = io.MultiWriter(os.Stdout)

8️⃣ Route Grouping in Gin

Used to organize routes:

api := router.Group("/api")
{
    api.GET("/users", getUsers)
    api.POST("/users", createUser)
}


Nested route groups:

admin := api.Group("/admin")
{
    admin.GET("/stats", adminStats)
}

9️⃣ Basic Auth in Gin
authorized := router.Group("/", gin.BasicAuth(gin.Accounts{
    "admin": "12345",
}))

authorized.GET("/home", func(c *gin.Context) {
    user := c.MustGet(gin.AuthUserKey).(string)
    c.JSON(200, gin.H{"message": "Welcome " + user})
})

🔟 What is Middleware in Go?

Middleware is a function that runs before or after an endpoint.

Used for:

Authentication

Logging

Rate limiting

Request validation

Custom headers

1️⃣1️⃣ How to Write Middleware (Different Ways)
Basic Middleware
func MyMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        println("Middleware executed")
        c.Next()
    }
}

1️⃣2️⃣ Apply Middleware
Apply to Whole App
router.Use(MyMiddleware())

Apply to Route Group
api := router.Group("/api")
api.Use(MyMiddleware())

Apply to Single Route
router.GET("/home", MyMiddleware(), homeHandler)

1️⃣3️⃣ Logging in Gin

Gin has built-in logging middleware.

Default logger activated by:

router := gin.Default()

1️⃣4️⃣ How Default Logging Works

Default logs example:

[GIN] 200 | 12ms | GET /home

1️⃣5️⃣ Custom Log Format (Real Example)
router.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
    return fmt.Sprintf("TIME: %v | METHOD: %s | PATH: %s | STATUS: %d\n",
        param.TimeStamp, param.Method, param.Path, param.StatusCode)
}))

1️⃣6️⃣ Write Logs to File
f, _ := os.Create("gin.log")
gin.DefaultWriter = io.MultiWriter(f, os.Stdout)

1️⃣7️⃣ Control Console Coloring

Enable color:

gin.ForceConsoleColor()


Disable color:

gin.DisableConsoleColor()

1️⃣8️⃣ Logging in JSON Format (Production Style)
router.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
    log := map[string]interface{}{
        "status":  param.StatusCode,
        "method":  param.Method,
        "path":    param.Path,
        "latency": param.Latency,
        "ip":      param.ClientIP,
    }

    jsonData, _ := json.Marshal(log)
    return string(jsonData) + "\n"
}))

✅ Final Notes

This README includes:

✔ Full explanation of Gin
✔ Routing (GET, POST, Query, Params)
✔ Middleware concepts & usage
✔ Route grouping
✔ Basic Authentication
✔ Logging, formatting, JSON logs
✔ Real-world production tips