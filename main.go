package main

import (
	"net/http"
	"os"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/es"
	"github.com/go-playground/locales/tr"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	enTranslations "github.com/go-playground/validator/v10/translations/en"
	esTranslations "github.com/go-playground/validator/v10/translations/es"
	trTranslations "github.com/go-playground/validator/v10/translations/tr"
)

type Person struct {
	Name string `json:"name" binding:"required"`
	Age  int    `json:"age" binding:"required"`
}

var translator ut.Translator

func initValidator(lang string) {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		panic("validator engine cannot get")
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

	// create a new translator
	trLocale := tr.New()
	esLocale := es.New()
	enLocale := en.New()

	// create a new universal translator with Turkish locale
	uni := ut.New(enLocale, enLocale, trLocale, esLocale)

	translator, ok = uni.GetTranslator(lang)
	if !ok {
		translator, _ = uni.GetTranslator("en")
	}

	switch lang {
	case "tr":
		if err := trTranslations.RegisterDefaultTranslations(v, translator); err != nil {
			panic(err)
		}
	case "es":
		if err := esTranslations.RegisterDefaultTranslations(v, translator); err != nil {
			panic(err)
		}
	default:
		if err := enTranslations.RegisterDefaultTranslations(v, translator); err != nil {
			panic(err)
		}
	}

}

func main() {
	lang := strings.ToLower(strings.TrimSpace(os.Getenv("APP_LANG")))
	if lang == "" {
		lang = "en"
	}
	initValidator(lang)
	r := gin.Default()

	r.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "hello world")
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
		// c.ShouldBindJSON -->  json parse and binding.Validator.Engine
		c.JSON(http.StatusOK, gin.H{"message": "Person received", "person": person})

		/*
					c.ShouldBindJSON(&person)

			- read Request body, decode to JSON body (like json.Unmarshal )
			- if decode successful, automatically validate struct via binding.Validator.Engine()

		*/
	})

	r.Run(":8080")

}
