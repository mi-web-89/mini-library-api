package api

import (
	"mini-library-api/api/handlers"
	"mini-library-api/api/middlewares"
	"mini-library-api/modules/auth"
	"mini-library-api/modules/books"
	"mini-library-api/modules/categories"
	"mini-library-api/modules/rents"
	"mini-library-api/modules/users"
	"mini-library-api/pkg/fileupload"
	"mini-library-api/pkg/rajaongkir"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"

	zapMiddleware "github.com/gofiber/contrib/v3/zap"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func NewApp(repository *gorm.DB, cld *cloudinary.Cloudinary, jwtConfig middlewares.JWTConfig) *fiber.App {
	var (
		app = fiber.New()
		// uploader = fileupload.InitUploader(cld)
		uploader  = &fileupload.CloudinaryUploader{Cld: cld}
		roService = rajaongkir.InitService()

		authService     = auth.New(repository)
		userService     = users.New(repository)
		categoryService = categories.New(repository)
		bookService     = books.New(repository)
		rentService     = rents.New(repository)

		authHandler     = handlers.NewAuth(authService, jwtConfig)
		usersHandler    = handlers.NewUsers(userService, uploader)
		categoryHandler = handlers.NewCategories(categoryService)
		bookHandler     = handlers.NewBooks(bookService, uploader)
		rentHandler     = handlers.NewRents(rentService, userService, roService)
	)

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	logMiddleware := middlewares.LoggerConfig{Config: zapMiddleware.Config{
		Logger: logger,
	}}

	jwtMiddleware := jwtConfig.Init()

	app.Use(logMiddleware.Init())
	app.Use(helmet.New())

	authRoutes := app.Group("/api/v1/auth")

	authRoutes.Post("/register", middlewares.ValidateBody(&auth.RegisterRequest{}), authHandler.Register)
	authRoutes.Post("/login", middlewares.ValidateBody(&auth.LoginRequest{}), authHandler.Login)

	userRoutes := app.Group("/api/v1", jwtMiddleware, middlewares.VerifyToken())

	userRoutes.Get("/profile", usersHandler.GetProfile)
	userRoutes.Patch("/profile/edit", middlewares.ValidateBody(&users.EditProfileRequest{}), usersHandler.EditProfile)

	categoryRoutes := app.Group("api/v1", jwtMiddleware, middlewares.VerifyToken())
	categoryRoutes.Get("/categories", categoryHandler.GetAll)
	categoryRoutes.Get("/categories/:id", categoryHandler.GetById)
	categoryRoutes.Post("/categories", middlewares.VerifyAdmin(), middlewares.ValidateBody(&categories.CategoryRequest{}), categoryHandler.Create)
	categoryRoutes.Patch("/categories/:id", middlewares.VerifyAdmin(), middlewares.ValidateBody(&categories.CategoryRequest{}), categoryHandler.Update)
	categoryRoutes.Delete("/categories/:id", middlewares.VerifyAdmin(), categoryHandler.Delete)

	bookRoutes := app.Group("api/v1", jwtMiddleware, middlewares.VerifyToken())
	bookRoutes.Get("/books", bookHandler.GetAll)
	bookRoutes.Get("/books/:id", bookHandler.GetById)
	bookRoutes.Get("/books/category/:id", bookHandler.GetByCategory)
	bookRoutes.Post("/books", middlewares.VerifyAdmin(), middlewares.ValidateBody(&books.BookRequest{}), bookHandler.Create)
	bookRoutes.Patch("/books/:id", middlewares.VerifyAdmin(), middlewares.ValidateBody(&books.BookRequest{}), bookHandler.Update)
	bookRoutes.Delete("/books/:id", middlewares.VerifyAdmin(), bookHandler.Delete)

	rentRoutes := app.Group("api/v1", jwtMiddleware, middlewares.VerifyToken())
	rentRoutes.Get("/rents", middlewares.VerifyAdmin(), rentHandler.GetAll)
	rentRoutes.Get("/rents/me", rentHandler.GetByUser)
	rentRoutes.Get("/rents/:id", rentHandler.GetById)
	rentRoutes.Post("/rents", middlewares.ValidateBody(&rents.RentRequest{}), rentHandler.Create)
	rentRoutes.Patch("/rents/:id", middlewares.VerifyAdmin(), middlewares.ValidateBody(&rents.UpdateRentRequest{}), rentHandler.Update)
	rentRoutes.Delete("/rents/:id", middlewares.VerifyAdmin(), rentHandler.Delete)

	return app
}
