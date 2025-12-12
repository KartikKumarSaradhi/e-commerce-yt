package main

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/kartikkumarsaradhi/ecommerce-yt/controllers"
	"github.com/kartikkumarsaradhi/ecommerce-yt/database"
	"github.com/kartikkumarsaradhi/ecommerce-yt/middlewares"
	"github.com/kartikkumarsaradhi/ecommerce-yt/routes"
)


func main() {
	port:= os.Getenv("PORT")
	if port==""{
		port="8000"
	}

	app:= controllers.NewApplication(database.ProductData(database.Client,"Products"),database.UserData(database.Client,"Users"))

	router:= gin.New()
	router.Use(gin.Logger())

	router.UserRoutes(router)
	router.Use(middlewares.Authentication())

	router.GET("/addtocart",app.AddToCart())
	router.GET("/removeitem",app.RemoveItem())
	router.GET("/cartcheckout",app.CartCheckout())
	router.GET("/instantbuy",app.InstantBuy())


	log.Fatal(router.Run(":"+port))




}