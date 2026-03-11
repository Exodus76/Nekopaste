package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type PasteShit struct {
	FileName       string `redis:"filename"`
	Message        string `redis:"message"`
	MessageEncoded string `redis:"encoded"`
	Password       []byte `redis:"password"`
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
	ctx := c.Request.Context()
	uri := PasteID{}
	// binding to URI
	if err := c.BindUri(&uri); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, err)
		return
	}

	auth := false

	val, err := client.HGetAll(ctx, uri.Id).Result()
	if err != nil {
		log.Println("Error getting paste", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Error getting paste"})
	}

	//time to expire
	ttl, err := client.TTL(ctx, uri.Id).Result()
	if err != nil {
		log.Println("Error getting ttl", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Error getting ttl"})
	}

	//is Expired
	switch ttl {
	case -2:
		c.Redirect(http.StatusSeeOther, "/paste")
		return
	case -1:
		ttl = 0
	}

	//if no encryption
	if len(val["password"]) == 0 {
		auth = true
	}

	//encoding the string to base64 for download
	me := base64.URLEncoding.EncodeToString([]byte(val["message"]))

	formData := PasteShit{FileName: val["filename"], Message: val["message"], MessageEncoded: me, Auth: auth, Context: c, TTL: ttl}

	c.HTML(http.StatusOK, "displayPaste.html", formData)
}

func newPaste(c *gin.Context, client *redis.Client) {
	ctx := c.Request.Context()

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
		FileName: c.PostForm("filename"),
		Message:  c.PostForm("message"),
		Password: []byte(c.PostForm("password")),
	}

	encryptedPassword, err := bcrypt.GenerateFromPassword(formData.Password, bcrypt.DefaultCost)
	if err != nil {
		log.Println("Error encrypting password", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Error encrypting password"})
		return
	}

	formData.Password = encryptedPassword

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

	// unixTime := time.Now().Add(time.Until(expiration)).Unix()
	unixTime := expiration.Unix()

	//check for duplicate (just in case) -- this was stupid
	// val := client.HGetAll(ctx, id).Err()
	// if val != nil {
	// 	id = getBase62(10)
	// }

	err = client.HSet(ctx, id, formData).Err()
	if err != nil {
		log.Println("Error setting paste", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Error setting paste"})
		return
	}

	err = client.ExpireAt(ctx, id, time.Unix(unixTime, 0)).Err()
	if err != nil {
		log.Println("Error setting expiration", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Error setting expiration"})
		return
	}

	c.Redirect(http.StatusSeeOther, "/paste/"+id)
}

var base62chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func getBase62(length int) string {
	sb := make([]byte, length)

	for i := range length {
		n, err := rand.Int(rand.Reader, big.NewInt(62))
		if err != nil {
			log.Fatal("Error generating random number", err)
		}
		sb[i] = base62chars[n.Int64()]
	}

	return string(sb)
}

func authPaste(c *gin.Context, client *redis.Client) {
	ctx := c.Request.Context()
	uri := PasteID{}
	// binding to URI
	if err := c.BindUri(&uri); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, err)
		return
	}
	val, err := client.HGetAll(ctx, uri.Id).Result()
	if err != nil {
		log.Println("Error getting paste", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Error getting paste"})
		return
	}

	if len(val) == 0 {
		c.Redirect(http.StatusSeeOther, "/paste")
		return
	}

	//time to expire
	ttl, err := client.TTL(ctx, uri.Id).Result()
	if err != nil {
		log.Println("Error getting ttl", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Error getting ttl"})
		return
	}

	//is Expired
	switch ttl {
	case -2:
		c.Redirect(http.StatusSeeOther, "/paste")
		return
	case -1:
		ttl = 0
	}

	me := base64.URLEncoding.EncodeToString([]byte(val["message"]))

	err = bcrypt.CompareHashAndPassword([]byte(val["password"]), []byte(c.PostForm("password")))
	if err != nil {
		c.HTML(http.StatusForbidden, "displayPaste.html", PasteShit{Auth: false, Context: c})
	} else {
		c.HTML(http.StatusAccepted, "displayPaste.html", PasteShit{FileName: val["filename"], Message: val["message"], MessageEncoded: me, Auth: true, TTL: ttl})
	}
}

func index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

func nobro(c *gin.Context) {
	c.Redirect(http.StatusSeeOther, "/paste")
}
