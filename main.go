package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/net/context"
)

// var client = redis.NewClient(&redis.Options{
// 	Addr:     "localhost:6379",
// 	Password: "65hfuAedc5EmV7QlAqDFhJa8kttbwfUwzzDG4ID7y1tY+31sr45iR3TKtlcI0IZhG+jsuWt6ugoIW3Aq",
// 	DB:       0,
// })

var ctx = context.Background()

func serveStaticFile(c *gin.Context) {
	c.Header("Cache-Control", "no-cache")
	c.Header("Cache-Control", "no-store")
	c.File("./images/brb.gif")
}

func main() {
	//rand.New(rand.NewSource(time.Now().UnixNano()))
	opt, err := redis.ParseURL("redis://:spRwlAFso3p82srfjfOupUpItk7Lrtp9VzCmu9d2WhHSh6Wixzp0cAHnoRdh6qNY@142.93.218.133:2360/0")
	if err != nil {
		panic(err)
	}
	fmt.Println("addr is", opt.Addr)
	fmt.Println("db is", opt.DB)
	fmt.Println("password is", opt.Password)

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
