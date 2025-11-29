package main

import (
    "regexp"
	"math"
	"strconv"
	"strings"
	
	"net/http"

    "github.com/google/uuid"
	"github.com/gin-gonic/gin"
)

type Items struct {
	ShortDesc	string	`json:"shortDescription"`
	Price		string	`json:"price"`
}

type Receipt struct {
	Retailer 	string 	`json:"retailer"`
	Date		string 	`json:"purchaseDate"`
	Time		string 	`json:"purchaseTime"`
	Total		string	`json:"total"`
	Items		[]Items	`json:"items"`
}

type ProcessResponse struct {
	ID string `json:"id"`
}

type PointsResponse struct {
	Points string `json:"points"`
}

type AllPoints struct {
	AllPoints []PointsResponse `json:"allpoints"`
}

var Points map[string]string

func getPoints(receipt Receipt) string {
	points := 0
	
	var nonAlphanumericRegex = regexp.MustCompile(`[^a-zA-Z0-9 ]+`)
	filteredRetailer := nonAlphanumericRegex.ReplaceAllString(receipt.Retailer, "")
	points += len(filteredRetailer)

	total, _ := strconv.ParseFloat(receipt.Total, 64)
	if (math.Mod(total, 0.25) == 0) {
		points += 25
	}

	dollar := math.Trunc(total)
	if (total - float64(dollar) == 0) {
		points += 50
	}

	totalItems := len(receipt.Items)
	for {
		totalItems -= 2
		if totalItems > 0 {
			points += 5
		} else {
			break
		}
	}

	for _,item := range receipt.Items {
		itemNoSpace := strings.TrimSpace(item.ShortDesc)
		if len(itemNoSpace) % 3 == 0 {
			strInt, _ := strconv.ParseFloat(item.Price, 64)
			points += int(math.Ceil(float64(strInt) * 0.2))
		}
	}

	day, _ := strconv.Atoi(strings.Split(receipt.Date, "-")[2])
	if day % 2 != 0 {
		points += 6
	}

	timeSplit := strings.Split(receipt.Time, ":")
	hour, _ := strconv.Atoi(timeSplit[0])
	minutes, _ := strconv.Atoi(timeSplit[1])
	if hour == 14 && minutes > 0 {
		points += 10
	} else if hour > 14 && hour < 16 {
		points += 10
	}

	return strconv.Itoa(points)
}

func postReceipt(c *gin.Context) {
	var newReceipt Receipt

	err := c.BindJSON(&newReceipt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid receipt format"})
		return
	}
	
	id := uuid.New()
	Points[id.String()] = getPoints(newReceipt)

	c.IndentedJSON(http.StatusCreated, ProcessResponse{ID: id.String()})
}

func getUserPoints(c *gin.Context) {
	id := c.Param("id")
	val, exists := Points[id]
	if exists {
		retPoints := PointsResponse {
			Points: val,
		}
		c.IndentedJSON(http.StatusOK, retPoints)
		return
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "id not found"})
}

func getAllPoints(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, Points)
}

func main()  {
	Points = make(map[string]string)

	router := gin.Default()
	router.POST("/receipts/process", postReceipt)
	router.GET("/receipts/:id/points", getUserPoints)
	router.GET("/receipts/points", getAllPoints)
	router.StaticFile("/favicon.ico", "./image.ico")

	router.Run("localhost:8000")
}