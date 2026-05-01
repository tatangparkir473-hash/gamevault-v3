package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type Game struct {
	ID, Name, Genre, Platform, Developer, Rating string
	Hours, Price                                  string
	Tags                                          []string
	Review                                        string
}

type Agent struct {
	Name, Model, Status, Runs, Tokens, Desc string
}

func main() {
	games := []Game{
		{ID: "1", Name: "Hollow Knight: Silksong", Genre: "Metroidvania", Platform: "PC / Switch", Developer: "Team Cherry", Rating: "9.4", Hours: "42", Price: "$14.99", Tags: []string{"Indie", "Action", "Adventure"}, Review: "Masterpiece of atmospheric design and tight combat mechanics"},
		{ID: "2", Name: "Hades II", Genre: "Roguelike", Platform: "PC", Developer: "Supergiant Games", Rating: "9.2", Hours: "86", Price: "$24.99", Tags: []string{"Roguelike", "Action", "Mythology"}, Review: "Supergiant surpasses the original with deeper combat and richer narrative"},
		{ID: "3", Name: "Celeste 2", Genre: "Platformer", Platform: "PC / Console", Developer: "Maddy Makes Games", Rating: "9.1", Hours: "18", Price: "$19.99", Tags: []string{"Platformer", "Pixel Art", "Story"}, Review: "Emotionally resonant precision platforming at its finest"},
		{ID: "4", Name: "Stardew Valley 2", Genre: "Farming Sim", Platform: "All Platforms", Developer: "ConcernedApe", Rating: "9.5", Hours: "200+", Price: "$14.99", Tags: []string{"Simulation", "RPG", "Co-op"}, Review: "The gold standard of farming sims, expanded in every way"},
		{ID: "5", Name: "Dead Cells: Return", Genre: "Roguelike", Platform: "PC / Console", Developer: "Motion Twin", Rating: "8.9", Hours: "65", Price: "$24.99", Tags: []string{"Roguelike", "Metroidvania", "Action"}, Review: "Fast-paced roguelike combat with incredible weapon variety"},
		{ID: "6", Name: "Outer Wilds: Echoes", Genre: "Exploration", Platform: "PC / Console", Developer: "Mobius Digital", Rating: "9.3", Hours: "25", Price: "$14.99", Tags: []string{"Exploration", "Puzzle", "Space"}, Review: "A profound exploration of curiosity and the cosmos"},
	}

	agents := []Agent{
		{Name: "Game Curator", Model: "MiMo V2.5 Pro", Status: "active", Runs: "1,560", Tokens: "9.8M", Desc: "Discovers and recommends indie games based on play history and preferences"},
		{Name: "Review Analyzer", Model: "MiMo V2.5", Status: "active", Runs: "980", Tokens: "5.4M", Desc: "Analyzes community reviews and generates consensus summaries"},
		{Name: "Price Tracker", Model: "MiMo V2.5", Status: "idle", Runs: "2,340", Tokens: "4.2M", Desc: "Monitors deals, bundles, and price drops across storefronts"},
		{Name: "Completion Predictor", Model: "MiMo V2.5 Pro", Status: "active", Runs: "670", Tokens: "7.1M", Desc: "Estimates completion time based on playstyle and skill level"},
	}

	funcMap := template.FuncMap{
		"join": strings.Join,
	}
	t := template.Must(template.New("").Funcs(funcMap).ParseGlob("templates/*.html"))

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	r.SetHTMLTemplate(t)
	r.Static("/static", "./static")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "dashboard.html", gin.H{"games": games, "agents": agents})
	})
	r.GET("/library", func(c *gin.Context) {
		c.HTML(http.StatusOK, "library.html", gin.H{"games": games})
	})
	r.GET("/game/:id", func(c *gin.Context) {
		for _, g := range games {
			if g.ID == c.Param("id") {
				c.HTML(http.StatusOK, "game-detail.html", gin.H{"game": g, "agents": agents})
				return
			}
		}
		c.String(404, "Not found")
	})
	r.GET("/agents", func(c *gin.Context) {
		c.HTML(http.StatusOK, "agents.html", gin.H{"agents": agents})
	})
	r.GET("/api/games", func(c *gin.Context) { c.JSON(200, games) })

	fmt.Println("GameVault on :6300")
	r.Run(":6300")
}
