package database

import "errors"

var(
	ErrCantFindProduct = errors.New("cant find the product")
	ErrCantDecodeProducts = errors.New("cant find the product")
	ErrUserIdIsNotValid = errors.New("this user is not valid")
	ErrCantUpdateCart = errors.New("cannot add Product to Cart")
	ErrCantRemoveItemCart = errors.New("cannot remove This Item From Cart")
	ErrCantGetItem = errors.New("cannot Get This Item")
	ErrCantBuyCartItem = errors.New("cannot Buy This Cart Item")
)

func AddProductToCart(){}


func RemoveCartItem(){}


func BuyItemFromCart(){}

func InstantBuyer(){

}