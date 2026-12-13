package router

import (
	"errors"
	"net/http"
	"strconv"

	"example.com/go-crud-api/auth"
	"example.com/go-crud-api/db"
	"example.com/go-crud-api/omdb"
	"example.com/go-crud-api/repositories"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func InitRouter() *gin.Engine {
	r := gin.Default()

	// Public Routes
	r.POST("/login", login)

	// Protected Routes with rate limiting
	r.GET("/movies", auth.AuthMiddleware(), getMovies)
	r.GET("/omdb_movies", func(c *gin.Context) {
		query := c.Query("query")
		omdbMovies, err := omdb.FetchMovies(query)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Convert and store the fetched movies in the database
		for _, omdbMovie := range omdbMovies {
			movie := repositories.Movie{
				Title:      omdbMovie.Title,
				Year:       omdbMovie.Year,
				Rated:      omdbMovie.Rated,
				Released:   omdbMovie.Released,
				Runtime:    omdbMovie.Runtime,
				Genre:      omdbMovie.Genre,
				Director:   omdbMovie.Director,
				Writer:     omdbMovie.Writer,
				Actors:     omdbMovie.Actors,
				Plot:       omdbMovie.Plot,
				Language:   omdbMovie.Language,
				Country:    omdbMovie.Country,
				Awards:     omdbMovie.Awards,
				Poster:     omdbMovie.Poster,
				Metascore:  omdbMovie.Metascore,
				ImdbRating: omdbMovie.ImdbRating,
				ImdbVotes:  omdbMovie.ImdbVotes,
				ImdbID:     omdbMovie.ImdbID,
				Type:       omdbMovie.Type,
				DVD:        omdbMovie.DVD,
				BoxOffice:  omdbMovie.BoxOffice,
				Production: omdbMovie.Production,
				Website:    omdbMovie.Website,
			}

			_, err := db.MovieRepo.Create(&movie)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Error storing movie in database: " + err.Error()})
				return
			}
		}

		c.JSON(http.StatusOK, omdbMovies)
	})
	r.GET("/movies/:id", auth.AuthMiddleware(), getMovie)
	r.POST("/movies", auth.AuthMiddleware(), postMovie)
	r.PUT("/movies/:id", auth.AuthMiddleware(), updateMovie)
	r.DELETE("/movies/:id", auth.AuthMiddleware(), deleteMovie)

	return r
}

func login(ctx *gin.Context) {
	var credentials struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := ctx.ShouldBindJSON(&credentials); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	user, err := db.UserRepo.GetUserByUsername(credentials.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && !auth.CheckPasswordHash(credentials.Password, user.Password)) {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to authenticate"})
		return
	}

	token, err := auth.GenerateToken(strconv.FormatUint(uint64(user.ID), 10))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to authenticate"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"token": token})
}

func RegisterUserRoutes(router *gin.Engine, userRepository repositories.UserRepository) {
	router.GET("/user/:id", func(c *gin.Context) {
		id := c.Param("id")

		// Convert the id from string to uint
		userID, err := strconv.ParseUint(id, 10, 32) // Parse to uint
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		// Convert to uint
		user, err := userRepository.GetUserByID(uint(userID))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"user": user})
	})
}

func postMovie(ctx *gin.Context) {
	var movie repositories.Movie // Updated reference
	if err := ctx.ShouldBindJSON(&movie); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := db.MovieRepo.Create(&movie)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, res)
}

func getMovies(ctx *gin.Context) {
	page := ctx.DefaultQuery("page", "1")
	pageSize := ctx.DefaultQuery("page_size", "10")
	filter := ctx.DefaultQuery("filter", "")

	// Convert page and pageSize to integers
	pageInt, _ := strconv.Atoi(page)
	pageSizeInt, _ := strconv.Atoi(pageSize)

	// Fetch movies from DB with pagination and filtering
	res, err := db.MovieRepo.FindWithPagination(pageInt, pageSizeInt, filter)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, res)
}

func getMovie(ctx *gin.Context) {
	id := ctx.Param("id")
	res, err := db.MovieRepo.FindByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, res)
}

func updateMovie(ctx *gin.Context) {
	var movie repositories.Movie // Updated reference
	if err := ctx.ShouldBindJSON(&movie); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id := ctx.Param("id")
	movie.ID = id
	res, err := db.MovieRepo.Update(&movie)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, res)
}

func deleteMovie(ctx *gin.Context) {
	id := ctx.Param("id")
	err := db.MovieRepo.Delete(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "movie deleted successfully"})
}
