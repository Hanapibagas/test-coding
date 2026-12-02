package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Product struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Picture     string `json:"picture"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Stok        int64  `json:"stok"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

var produst = []Product{
	{Id: "1", Name: "Blue Train", Picture: "John Coltrane", Description: "Data Dumy", Price: 1000, Stok: 10},
}

func getProducts(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, produst)
}

func createProduct(c *gin.Context) {
	var newProduct Product
	if newProduct.Name == "" || newProduct.Picture == "" ||
		newProduct.Description == "" || newProduct.Price == 0 ||
		newProduct.Stok == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "field product name, picture, description, price and stok requeried"})
		fmt.Println("error 1")
		return
	}
	fmt.Println("lolos validasi")

	if err := c.BindJSON(&newProduct); err != nil {
		return
	}

	produst = append(produst, newProduct)
	c.IndentedJSON(http.StatusOK, produst)
}

func updatedProductById(c *gin.Context) {
	id := c.Param("id")
	var newProduct Product

	for _, a := range produst {
		if a.Id == id {
			c.BindJSON(&newProduct)
			c.IndentedJSON(http.StatusOK, newProduct)
			return
		}
	}
}

func getProductById(c *gin.Context) {
	id := c.Param("id")

	// Loop over the list of albums, looking for
	// an album whose ID value matches the parameter.
	for _, a := range produst {
		if a.Id == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "product not found"})
}

func main() {
	router := gin.Default()
	router.GET("/products", getProducts)
	router.GET("/products/:id", getProductById)
	router.PUT("/products/:id", updatedProductById)
	router.POST("/product", createProduct)

	router.Run("localhost:8080")
}
