package main

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/tr"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	trTranslations "github.com/go-playground/validator/v10/translations/tr"
)

type Person struct {
	Name string `json:"name" binding:"required"`
	Age  int    `json:"age" binding:"required"`
}

var translator ut.Translator

func initValidator() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		panic("validator engine alınamadı")
	}

	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		tag := field.Tag.Get("json")
		if tag == "" {
			return field.Name
		}
		name := strings.Split(tag, ",")[0]
		if name == "-" || name == "" {
			return field.Name
		}
		return name
	})

	// create a new translator for Turkish (locale)
	trLocale := tr.New()

	// create a new universal translator with Turkish locale
	uni := ut.New(trLocale, trLocale)

	// get the translator for Turkish
	translator, _ = uni.GetTranslator("tr")

	if err := trTranslations.RegisterDefaultTranslations(v, translator); err != nil {
		panic(err)
	}
}
func main() {
	initValidator()
	r := gin.Default()

	r.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "merhaba dunya")
		// c.JSON(http.StatusOK, gin.H{"message": "merhaba dunya"})
	})

	r.POST("/person", func(c *gin.Context) {
		var person Person

		if err := c.ShouldBindJSON(&person); err != nil {
			if ve, ok := err.(validator.ValidationErrors); ok {
				out := make(map[string]string)
				for _, fe := range ve {
					out[fe.Field()] = fe.Translate(translator)
				}
				c.JSON(http.StatusBadRequest, gin.H{"errors": out})
				return

			}

			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// c.ShouldBindJSON -->  hem JSON parse hem de binding tag'lerine göre doğrulama yapıyor, hepsi bir arada.
		c.JSON(http.StatusOK, gin.H{"message": "Person received", "person": person})

		/*
					c.ShouldBindJSON(&person)'ın içinde aslında şu adımlar oluyor (Gin'in kaynak kodunu özetlersek):

			-Request body'sini oku, JSON'ı struct'a decode et (json.Unmarshal benzeri)
			-Decode başarılıysa, struct'ı binding.Validator.Engine() üzerinden otomatik doğrula
			-binding.Validator.Engine() dediğimiz şey aslında arka planda bir *validator.
			Validate instance'ı — Gin başlangıçta bunu kendisi oluşturup global olarak saklıyor.
		*/
	})

	r.Run(":8080")
	//r.Run(":8080") aslında arka planda tam olarak şunu yapıyor:
	//http.ListenAndServe(":8080", r)
}
