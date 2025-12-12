package routes

import (

	"github.com/kartikkumarsaradhi/ecommerce-yt/controllers"
	"github.com/gin-gonic/gin"
)


func UserRoutes(incomingRoutes *gin.Engine){
	incomingRoutes.POST("users/signin",controllers.userSignin())
	incomingRoutes.POST("users/signup")
	incomingRoutes.POST("admin/addproduct")
	incomingRoutes.GET("users/productview")
	incomingRoutes.GET("users/search")
}