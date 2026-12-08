package dependencies

import "github.com/gin-gonic/gin"

func newTestRouter(service ServiceInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/dependencies", NewHandler(service).ListDependenciesHandler)
	return router
}
