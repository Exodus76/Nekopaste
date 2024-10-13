package main

import (
	"encoding/base64"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type PasteShit struct {
	FileName       string `redis:"filename"`
	Message        string `redis:"message"`
	MessageEncoded string `redis:"encoded"`
	EncryptKey     string `redis:"ekey"`
	Auth           bool
	Context        *gin.Context
	TTL            time.Duration `redis:"ttl"`
}

type PasteID struct {
	Id string `json:"id" uri:"pasteID"`
}

func middlewareFunc(c *gin.Context) {
	if c.Request.URL.Path == "/favicon.ico" {
		c.AbortWithStatus(http.StatusNoContent)
		return
	}

	c.Next()
}

func getPaste(c *gin.Context, client *redis.Client) {
	uri := PasteID{}
	// binding to URI
	if err := c.BindUri(&uri); err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	auth := false

	val, err := client.HGetAll(ctx, uri.Id).Result()
	if err != nil {
		panic(err)
	}

	//time to expire
	ttl, err := client.TTL(ctx, uri.Id).Result()
	if err != nil {
		panic(err)
	}
	fmt.Println(ttl, "time to expire")
	//is Expired
	if ttl == -2 {
		c.Redirect(http.StatusSeeOther, "/paste")
		return
	} else if ttl == -1 {
		ttl = 0
	}

	//if no encryption
	if len(val["ekey"]) == 0 {
		auth = true
	}

	//encoding the string to base64 for download
	me := base64.URLEncoding.EncodeToString([]byte(val["message"]))

	formData := PasteShit{FileName: val["filename"], Message: val["message"], MessageEncoded: me, Auth: auth, Context: c, TTL: ttl}

	c.HTML(http.StatusOK, "displayPaste.html", formData)
}

func newPaste(c *gin.Context, client *redis.Client) {
	fmt.Println(c.Request.Method, "method")
	if c.Request.Method != http.MethodPost {
		c.Redirect(http.StatusSeeOther, "/paste")
		return
	}

	idChan := make(chan string)
	go func() {
		idChan <- getBase62(10)
	}()

	formData := PasteShit{
		FileName:   c.PostForm("filename"),
		Message:    c.PostForm("message"),
		EncryptKey: c.PostForm("ekey"),
	}

	expirationChan := make(chan time.Time)
	go func() {
		switch c.PostForm("expiry") {
		case "min":
			expirationChan <- time.Now().Add(15 * time.Minute)
		case "half":
			expirationChan <- time.Now().Add(30 * time.Minute)
		case "hrs":
			expirationChan <- time.Now().Add(24 * time.Hour)
		case "week":
			expirationChan <- time.Now().Add(7 * 24 * time.Hour)
		default:
			expirationChan <- time.Now().Add(15 * time.Minute)
		}
	}()
	id := <-idChan
	expiration := <-expirationChan

	unixTime := time.Now().Add(time.Until(expiration)).Unix()

	//check for duplicate (just in case)
	val := client.HGetAll(ctx, id).Err()
	if val == nil {
		id = getBase62(10)
	}

	err := client.HSet(ctx, id, formData).Err()
	if err != nil {
		panic(err)
	}

	err = client.ExpireAt(ctx, id, time.Unix(unixTime, 0)).Err()
	if err != nil {
		panic(err)
	}

	c.Redirect(http.StatusSeeOther, "/paste/"+id)
}

var base62chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func getBase62(length int) string {
	sb := make([]byte, length)

	for i := 0; i < length; i++ {
		sb[i] = base62chars[rand.Intn(62)]
	}

	return string(sb)
}

func authPaste(c *gin.Context, client *redis.Client) {
	uri := PasteID{}
	// binding to URI
	if err := c.BindUri(&uri); err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	val, _ := client.HGetAll(ctx, uri.Id).Result()

	if len(val) == 0 {
		c.Redirect(http.StatusSeeOther, "/paste")
	}

	//time to expire
	ttl, err := client.TTL(ctx, uri.Id).Result()
	if err != nil {
		panic(err)
	}

	//is Expired
	if ttl == -2 {
		c.Redirect(http.StatusSeeOther, "/paste")
		return
	} else if ttl == -1 {
		ttl = 0
	}

	me := base64.URLEncoding.EncodeToString([]byte(val["message"]))

	if val["ekey"] == c.PostForm("ekey") {
		c.HTML(http.StatusAccepted, "displayPaste.html", PasteShit{FileName: val["filename"], Message: val["message"], MessageEncoded: me, Auth: true, TTL: ttl})
	} else {
		c.HTML(http.StatusForbidden, "displayPaste.html", PasteShit{Auth: false, Context: c})
	}
}

func index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

func nobro(c *gin.Context) {
	c.Redirect(http.StatusSeeOther, "/paste")
}
