package models

import (
    "go.mongodb.org/mongo-driver/bson/primitive"
    "time"
)

type User struct {
    ID              primitive.ObjectId `json:"_id" bson:"_id"`
    First_Name      *string            `json:"first_name" bson:"first_name" validate:"required, min=2, max=10"`
    Last_Name       *string            `json:"last_name" bson:"last_name" validate:"required, min=2, max=10"`
    Password        *string            `json:"password" bson:"password" validate:"required, min=6"`
    Email           *string            `json:"email" bson:"email" validate:"email,required"`
    Phone           *string            `json:"phone" bson:"phone" validate:"required"`
    Token           *string            `json:"token" bson:"token"`
    Refresh_Token   *string            `json:"refresh_token" bson:"refresh_token"`
    Created_At      time.Time          `json:"created_at" bson:"created_at"`
    Updated_At      time.Time          `json:"updated_at" bson:"updated_at"`
    User_ID         string             `json:"user_id" bson:"user_id"`

    UserCart        []ProductUser      `json:"usercart" bson:"usercart"`
    Address_Details []Address          `json:"address" bson:"address"`
    Order_Status    []Order            `json:"order" bson:"order"`
}

type Product struct {
    Product_ID   primitive.ObjectId `json:"_id" bson:"_id"`
    Product_Name *string            `json:"product_name" bson:"product_name"`
    Price        *uint64            `json:"price" bson:"price"`
    Rating       *uint8             `json:"rating" bson:"rating"`
    Image        *string            `json:"image" bson:"image"`
}

type ProductUser struct {
    Product_ID   primitive.ObjectId `json:"_id" bson:"_id"`
    Product_Name *string            `json:"product_name" bson:"product_name"`
    Price        int                `json:"price" bson:"price"`
    Rating       *uint8             `json:"rating" bson:"rating"` // match Product
    Image        *string            `json:"image" bson:"image"`
}

type Address struct {
    Address_ID primitive.ObjectId `json:"_id" bson:"_id"`
    House      *string            `json:"house" bson:"house"`
    Street     *string            `json:"street" bson:"street"`
    City       *string            `json:"city" bson:"city"`
    Pincode    *string            `json:"pincode" bson:"pincode"`
}

type Order struct {
    Order_ID       primitive.ObjectId `json:"_id" bson:"_id"`
    Order_Cart     []ProductUser      `json:"order_list" bson:"order_list"` // FIXED
    Ordered_At     time.Time          `json:"ordered_at" bson:"ordered_at"`
    Price          int                `json:"total_price" bson:"total_price"`
    Discount       *int               `json:"discount" bson:"discount"`
    Payment_Method []Payment          `json:"payment_method" bson:"payment_method"`
}

type Payment struct {
    Digital bool `json:"digital" bson:"digital"`
    COD     bool `json:"cod" bson:"cod"`
}
