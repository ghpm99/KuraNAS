package app

import "github.com/gin-gonic/gin"

func SetUpRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	configureEncodedPathParams(router)
	return router
}

func newProductionRouter(options ...gin.OptionFunc) *gin.Engine {
	router := gin.Default(options...)
	configureEncodedPathParams(router)
	return router
}

func configureEncodedPathParams(router *gin.Engine) {
	router.UseRawPath = true
	router.UnescapePathValues = true
}
