package main

import (
	_ "embed"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

//go:embed openapi.yaml
var openapiSpec []byte

const swaggerHTML = `<!doctype html><html><head><title>Каталог курсов — API</title>
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist/swagger-ui.css"></head>
<body><div id="ui"></div>
<script src="https://unpkg.com/swagger-ui-dist/swagger-ui-bundle.js"></script>
<script>SwaggerUIBundle({url: "/openapi.yaml", dom_id: "#ui"})</script></body></html>`

type api struct {
	catalog *courseCatalog
}

func (a *api) routes() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), accessLog)

	r.GET("/ping", a.ping)
	r.GET("/courses", a.listCourses)
	r.POST("/courses", a.createCourse)
	r.GET("/courses/:id", a.getCourse)
	r.POST("/analyze", a.analyzeOrder)
	r.GET("/openapi.yaml", func(c *gin.Context) { c.Data(http.StatusOK, "application/yaml", openapiSpec) })
	r.GET("/docs", func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerHTML)) })
	return r
}

func accessLog(c *gin.Context) {
	started := time.Now()
	c.Next()
	log.Printf("[%d] %s %s %v", c.Writer.Status(), c.Request.Method, c.Request.URL.Path, time.Since(started).Round(time.Microsecond))
}

func (a *api) ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "pong"})
}

func (a *api) listCourses(c *gin.Context) {
	c.JSON(http.StatusOK, a.catalog.all())
}

func (a *api) createCourse(c *gin.Context) {
	var course Course
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, a.catalog.add(course))
}

func (a *api) getCourse(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id должен быть числом"})
		return
	}
	course, found := a.catalog.byID(id)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "курс не найден"})
		return
	}
	c.JSON(http.StatusOK, course)
}

func (a *api) analyzeOrder(c *gin.Context) {
	var req OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, summarize(req))
}
