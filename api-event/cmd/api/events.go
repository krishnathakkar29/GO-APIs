package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/krishnathakkar29/api-event/internal/database"
)

func (app *application) createEvent(c *gin.Context) {
	var event database.Event

	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	err := app.models.Events.Insert(&event)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create the event"})
		return
	}

	c.JSON(http.StatusCreated, event)

}

func (app *application) updateEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": "Failed to retrieve the event"})
		return
	}

	existingEvent , _ := app.models.Events.Get(id)

	if existingEvent != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to retrieve the event"})
		return
	}

	updatedEvent := &database.Event{}

	if err := c.ShouldBindJSON(updatedEvent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updatedEvent.Id = id

	if err := app.models.Events.Update(updatedEvent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedEvent)
}

func (app *application) getAllEvents(c *gin.Context) {
	events, err := app.models.Events.GetAll()

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (app *application) deleteEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := app.models.Events.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error ": "failed to delete the event"})
	}

	c.JSON(http.StatusNoContent, nil)
}
