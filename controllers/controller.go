package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/kartikkumarsaradhi/ecommerce-yt/models"
	"go.mongodb.org/mongo-driver/bson"
)


func HashedPassword(password string) string {

}


func VerifyPassword(userPassword string, givenPassword string) (bool, string){

}

func Signup() gin.HandlerFunc{

	return func(c *gin.Context){

	var Validate = validator.New()

	var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)

	defer cancel()
	
	var user models.User

	if err:= c.BindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	validationErr := Validate.Struct(user)
	if validationErr != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": validationErr})
		return
	}

	count, err := UserCollection.CountDocuments(ctx, bson.M{"email":user.Email})
	if err != nil{
		log.Panic(err)

	}
}
}

func Login() gin.HandlerFunc{

}


func ProductViewerAdmin() gin.HandlerFunc{

}

func SearchProduct() gin.HandlerFunc{

}

func SearchProductByQuery() gin.HandlerFunc{

}