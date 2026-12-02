package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

type Product struct {
	Id          string    `json:"id"`
	Name        string    `json:"name"`
	Picture     string    `json:"picture"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	Stok        int64     `json:"stok"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

var db *sql.DB

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	return value
}

func initDB() {
	host := getEnv("DB_HOST", "127.0.0.1")
	port := getEnv("DB_PORT", "3306")
	user := getEnv("DB_USER", "root")
	password := getEnv("DB_PASSWORD", "root")
	name := getEnv("DB_NAME", "test_interview")

	admin, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%s)/", user, password, host, port))
	if err != nil {
		log.Fatal("failed open mysql: ", err)
	}

	for i := 0; i < 30; i++ {
		err = admin.Ping()
		if err == nil {
			break
		}

		log.Println("waiting for mysql:", err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("failed connect to mysql: ", err)
	}

	_, err = admin.Exec("CREATE DATABASE IF NOT EXISTS `" + name + "`")
	if err != nil {
		log.Fatal("failed create database: ", err)
	}

	err = admin.Close()
	if err != nil {
		log.Fatal("failed close connection: ", err)
	}

	db, err = sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=UTC", user, password, host, port, name))
	if err != nil {
		log.Fatal("failed open database: ", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("failed connect to database: ", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS products (
			id VARCHAR(36) NOT NULL,
			name VARCHAR(255) NOT NULL,
			picture VARCHAR(255) NOT NULL,
			description TEXT NOT NULL,
			price BIGINT NOT NULL,
			stok BIGINT NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			PRIMARY KEY (id)
		)
	`)
	if err != nil {
		log.Fatal("failed create table products: ", err)
	}

	var total int
	err = db.QueryRow("SELECT COUNT(*) FROM products").Scan(&total)
	if err != nil {
		log.Fatal("failed count products: ", err)
	}

	if total == 0 {
		_, err = db.Exec(
			"INSERT INTO products (id, name, picture, description, price, stok) VALUES (?, ?, ?, ?, ?, ?)",
			uuid.New().String(), "Blue Train", "https://example.com/blue-train.jpg", "Data Dummy", 1000, 10,
		)
		if err != nil {
			log.Fatal("failed insert product: ", err)
		}
	}
}

func findProductById(id string) (Product, bool, error) {
	var product Product

	err := db.QueryRow(
		"SELECT id, name, picture, description, price, stok, created_at, updated_at FROM products WHERE id = ?", id,
	).Scan(&product.Id, &product.Name, &product.Picture, &product.Description, &product.Price, &product.Stok, &product.CreatedAt, &product.UpdatedAt)
	if err == sql.ErrNoRows {
		return product, false, nil
	}

	if err != nil {
		return product, false, err
	}

	return product, true, nil
}

func validateProduct(product Product) bool {
	if product.Name == "" || product.Picture == "" || product.Description == "" || product.Price == 0 || product.Stok == 0 {
		return false
	}

	return true
}

func getProducts(c *gin.Context) {
	rows, err := db.Query("SELECT id, name, picture, description, price, stok, created_at, updated_at FROM products ORDER BY created_at DESC")
	if err != nil {
		log.Println("get products:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}
	defer rows.Close()

	products := []Product{}
	for rows.Next() {
		var product Product
		err = rows.Scan(&product.Id, &product.Name, &product.Picture, &product.Description, &product.Price, &product.Stok, &product.CreatedAt, &product.UpdatedAt)
		if err != nil {
			log.Println("scan product:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			return
		}

		products = append(products, product)
	}

	c.JSON(http.StatusOK, products)
}

func getProductById(c *gin.Context) {
	id := c.Param("id")

	product, found, err := findProductById(id)
	if err != nil {
		log.Println("get product:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}

	if !found {
		c.JSON(http.StatusNotFound, gin.H{"message": "product not found"})
		return
	}

	c.JSON(http.StatusOK, product)
}

func createProduct(c *gin.Context) {
	var newProduct Product

	err := c.ShouldBindJSON(&newProduct)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}

	if !validateProduct(newProduct) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "field product name, picture, description, price and stok required"})
		return
	}

	newProduct.Id = uuid.New().String()

	_, err = db.Exec(
		"INSERT INTO products (id, name, picture, description, price, stok) VALUES (?, ?, ?, ?, ?, ?)",
		newProduct.Id, newProduct.Name, newProduct.Picture, newProduct.Description, newProduct.Price, newProduct.Stok,
	)
	if err != nil {
		log.Println("create product:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}

	product, _, err := findProductById(newProduct.Id)
	if err != nil {
		log.Println("get new product:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, product)
}

func updatedProductById(c *gin.Context) {
	id := c.Param("id")

	_, found, err := findProductById(id)
	if err != nil {
		log.Println("get product:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}

	if !found {
		c.JSON(http.StatusNotFound, gin.H{"message": "product not found"})
		return
	}

	var input Product
	err = c.ShouldBindJSON(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}

	if !validateProduct(input) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "field product name, picture, description, price and stok required"})
		return
	}

	_, err = db.Exec(
		"UPDATE products SET name = ?, picture = ?, description = ?, price = ?, stok = ?, updated_at = NOW() WHERE id = ?",
		input.Name, input.Picture, input.Description, input.Price, input.Stok, id,
	)
	if err != nil {
		log.Println("update product:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}

	product, _, err := findProductById(id)
	if err != nil {
		log.Println("get updated product:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, product)
}

func deleteProductById(c *gin.Context) {
	id := c.Param("id")

	result, err := db.Exec("DELETE FROM products WHERE id = ?", id)
	if err != nil {
		log.Println("delete product:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}

	total, err := result.RowsAffected()
	if err != nil {
		log.Println("count deleted product:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
		return
	}

	if total == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "product not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "product deleted", "id": id})
}

func main() {
	initDB()
	defer db.Close()

	router := gin.Default()
	router.GET("/products", getProducts)
	router.GET("/products/:id", getProductById)
	router.POST("/products", createProduct)
	router.PUT("/products/:id", updatedProductById)
	router.DELETE("/products/:id", deleteProductById)

	router.Run(":" + getEnv("APP_PORT", "8080"))
}
