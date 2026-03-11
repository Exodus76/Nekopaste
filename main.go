package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func serveStaticFile(c *gin.Context) {
	c.Header("Cache-Control", "no-cache, no-store")
	c.File("./images/brb.gif")
}

func main() {
	//rand.New(rand.NewSource(time.Now().UnixNano()))

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	opt, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err != nil {
		panic(err)
	}

	// Create client as usually.
	rdc := redis.NewClient(opt)

	// fmt.Println(client.PoolStats(), "pool stats")
	r := gin.Default()

	r.Use(middlewareFunc)

	r.LoadHTMLGlob("templates/*")

	r.StaticFile("/paste/neko_stable.gif", "./images/neko_stable.gif")
	r.GET("/brb.gif", serveStaticFile)

	r.GET("/", nobro)
	r.GET("/paste", index)

	r.POST("/newpaste", func(c *gin.Context) {
		newPaste(c, rdc)
	})

	r.GET("/paste/:pasteID", func(c *gin.Context) {
		getPaste(c, rdc)
	})
	r.POST("/paste/:pasteID", func(c *gin.Context) {
		authPaste(c, rdc)
	})

	err = r.Run("localhost:6912")
	if err != nil {
		fmt.Println(err)
	}
}

//<p style="position: absolute;bottom: 0;right: 10px;color: darkgrey">Destroyed in <span style="color: #e0e1dd">{{.TTL}}</span></p>
