package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type todo struct {
	ID      	string
	Item    	string
	Completed 	bool
}


var todos = []todo {
	{ID: "1", Item: "Learn Go", Completed: false},
	{ID: "2", Item: "Build a web app", Completed: false},
	{ID: "3", Item: "Write tests", Completed: false},
}


func getTodos(context *gin.Context){
	context.IndentedJSON(http.StatusOK, todos)

}

func main () {
	router := gin.Default()
	router.GET("/todos", getTodos)
	router.Run("localhost:8080")
}