package routes

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/revrost/go-openrouter"
	"github.com/sarwanazhar/emailsender/controlers"
	"golang.org/x/oauth2"
)

var oauthStateString = "random-state" // protect against CSRF

func InitRoutes(router *gin.Engine, GoogleOauthConfig *oauth2.Config) {

	api_key := os.Getenv("OPENROUTER_API")
	if api_key == "" {
		fmt.Println("no api key openrouter")
	}

	client := openrouter.NewClient(api_key)

	router.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, World!")
	})

	AuthRoutes(router, GoogleOauthConfig)

	router.POST("/add/emails", controlers.AddEmails)

	router.POST("/emails/generate", func(ctx *gin.Context) {
		controlers.GenerateEmails(ctx, client)
	})

	router.GET("/emails/:id", controlers.GetEmailsByUserId)

	router.GET("/getalluser", controlers.GetAllUser)

}

func AuthRoutes(router *gin.Engine, GoogleOauthConfig *oauth2.Config) {
	router.GET("/auth/login", func(c *gin.Context) {
		url := GoogleOauthConfig.AuthCodeURL(oauthStateString, oauth2.AccessTypeOffline)
		c.Redirect(http.StatusTemporaryRedirect, url)
	})

	router.GET("/auth/callback", func(ctx *gin.Context) {
		controlers.HandleGoogleCallback(ctx, GoogleOauthConfig)
	})
}
