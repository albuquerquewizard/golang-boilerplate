# 🎯 Project Templates

This guide shows you how to quickly adapt this boilerplate for different types of projects. Each template includes the essential models, routes, and business logic you'll need.

## 🛒 E-commerce Project

### Models to Add

```go
// internal/models/product.go
type Product struct {
    ID          uint           `json:"id" gorm:"primaryKey"`
    Name        string         `json:"name" gorm:"not null"`
    Description string         `json:"description"`
    Price       float64        `json:"price" gorm:"not null"`
    Stock       int            `json:"stock" gorm:"not null;default:0"`
    CategoryID  uint           `json:"category_id"`
    Category    Category       `json:"category" gorm:"foreignKey:CategoryID"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// internal/models/category.go
type Category struct {
    ID          uint           `json:"id" gorm:"primaryKey"`
    Name        string         `json:"name" gorm:"not null;unique"`
    Description string         `json:"description"`
    Products    []Product      `json:"products" gorm:"foreignKey:CategoryID"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
}

// internal/models/order.go
type Order struct {
    ID        uint           `json:"id" gorm:"primaryKey"`
    UserID    uint           `json:"user_id"`
    User      User           `json:"user" gorm:"foreignKey:UserID"`
    Items     []OrderItem    `json:"items" gorm:"foreignKey:OrderID"`
    Total     float64        `json:"total" gorm:"not null"`
    Status    string         `json:"status" gorm:"not null;default:'pending'"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
}

// internal/models/order_item.go
type OrderItem struct {
    ID        uint     `json:"id" gorm:"primaryKey"`
    OrderID   uint     `json:"order_id"`
    ProductID uint     `json:"product_id"`
    Product   Product  `json:"product" gorm:"foreignKey:ProductID"`
    Quantity  int      `json:"quantity" gorm:"not null"`
    Price     float64  `json:"price" gorm:"not null"`
}
```

### Key Routes

```go
// internal/routes/routes.go
func SetupRoutes(app *fiber.App, ctrls *controllers.Controllers) {
    // ... existing routes ...
    
    // Product routes
    products := app.Group("/api/products")
    products.Get("/", ctrls.Product.List)
    products.Post("/", ctrls.Product.Create)
    products.Get("/:id", ctrls.Product.GetByID)
    products.Put("/:id", ctrls.Product.Update)
    products.Delete("/:id", ctrls.Product.Delete)
    
    // Category routes
    categories := app.Group("/api/categories")
    categories.Get("/", ctrls.Category.List)
    categories.Post("/", ctrls.Category.Create)
    
    // Order routes
    orders := app.Group("/api/orders")
    orders.Get("/", ctrls.Order.List)
    orders.Post("/", ctrls.Order.Create)
    orders.Get("/:id", ctrls.Order.GetByID)
    orders.Put("/:id/status", ctrls.Order.UpdateStatus)
}
```

## 📝 Blog Project

### Models to Add

```go
// internal/models/post.go
type Post struct {
    ID          uint           `json:"id" gorm:"primaryKey"`
    Title       string         `json:"title" gorm:"not null"`
    Content     string         `json:"content" gorm:"type:text"`
    Excerpt     string         `json:"excerpt"`
    AuthorID    uint           `json:"author_id"`
    Author      User           `json:"author" gorm:"foreignKey:AuthorID"`
    Tags        []Tag          `json:"tags" gorm:"many2many:post_tags;"`
    Comments    []Comment      `json:"comments" gorm:"foreignKey:PostID"`
    Published   bool           `json:"published" gorm:"default:false"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// internal/models/tag.go
type Tag struct {
    ID    uint   `json:"id" gorm:"primaryKey"`
    Name  string `json:"name" gorm:"not null;unique"`
    Posts []Post `json:"posts" gorm:"many2many:post_tags;"`
}

// internal/models/comment.go
type Comment struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    Content   string    `json:"content" gorm:"not null"`
    PostID    uint      `json:"post_id"`
    AuthorID  uint      `json:"author_id"`
    Author    User      `json:"author" gorm:"foreignKey:AuthorID"`
    ParentID  *uint     `json:"parent_id"` // For nested comments
    CreatedAt time.Time `json:"created_at"`
}
```

### Key Routes

```go
// internal/routes/routes.go
func SetupRoutes(app *fiber.App, ctrls *controllers.Controllers) {
    // ... existing routes ...
    
    // Public blog routes
    app.Get("/api/posts", ctrls.Post.ListPublic)
    app.Get("/api/posts/:id", ctrls.Post.GetByID)
    app.Get("/api/tags", ctrls.Tag.List)
    
    // Protected routes (require authentication)
    posts := app.Group("/api/admin/posts", middleware.AuthMiddleware())
    posts.Post("/", ctrls.Post.Create)
    posts.Put("/:id", ctrls.Post.Update)
    posts.Delete("/:id", ctrls.Post.Delete)
    posts.Put("/:id/publish", ctrls.Post.TogglePublish)
    
    // Comment routes
    app.Post("/api/posts/:id/comments", ctrls.Comment.Create)
    app.Get("/api/posts/:id/comments", ctrls.Comment.GetByPost)
}
```

## ✅ Task Management Project

### Models to Add

```go
// internal/models/project.go
type Project struct {
    ID          uint           `json:"id" gorm:"primaryKey"`
    Name        string         `json:"name" gorm:"not null"`
    Description string         `json:"description"`
    OwnerID     uint           `json:"owner_id"`
    Owner       User           `json:"owner" gorm:"foreignKey:OwnerID"`
    Members     []User         `json:"members" gorm:"many2many:project_members;"`
    Tasks       []Task         `json:"tasks" gorm:"foreignKey:ProjectID"`
    Status      string         `json:"status" gorm:"default:'active'"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
}

// internal/models/task.go
type Task struct {
    ID          uint           `json:"id" gorm:"primaryKey"`
    Title       string         `json:"title" gorm:"not null"`
    Description string         `json:"description"`
    ProjectID   uint           `json:"project_id"`
    Project     Project        `json:"project" gorm:"foreignKey:ProjectID"`
    AssigneeID  *uint          `json:"assignee_id"`
    Assignee    User           `json:"assignee" gorm:"foreignKey:AssigneeID"`
    Priority    string         `json:"priority" gorm:"default:'medium'"`
    Status      string         `json:"status" gorm:"default:'todo'"`
    DueDate     *time.Time     `json:"due_date"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}
```

### Key Routes

```go
// internal/routes/routes.go
func SetupRoutes(app *fiber.App, ctrls *controllers.Controllers) {
    // ... existing routes ...
    
    // Project routes
    projects := app.Group("/api/projects", middleware.AuthMiddleware())
    projects.Get("/", ctrls.Project.List)
    projects.Post("/", ctrls.Project.Create)
    projects.Get("/:id", ctrls.Project.GetByID)
    projects.Put("/:id", ctrls.Project.Update)
    projects.Delete("/:id", ctrls.Project.Delete)
    projects.Post("/:id/members", ctrls.Project.AddMember)
    
    // Task routes
    tasks := app.Group("/api/tasks", middleware.AuthMiddleware())
    tasks.Get("/", ctrls.Task.List)
    tasks.Post("/", ctrls.Task.Create)
    tasks.Get("/:id", ctrls.Task.GetByID)
    tasks.Put("/:id", ctrls.Task.Update)
    tasks.Delete("/:id", ctrls.Task.Delete)
    tasks.Put("/:id/status", ctrls.Task.UpdateStatus)
    tasks.Put("/:id/assign", ctrls.Task.Assign)
}
```

## 🏗️ How to Use These Templates

### 1. Choose Your Template
Pick the template that best fits your project type, or combine elements from multiple templates.

### 2. Add Models
- Copy the model structs to `internal/models/`
- Add them to the `Models()` function in `internal/models/models.go`
- Run the application to auto-create database tables

### 3. Create Repositories
- Add data access methods in `internal/repositories/`
- Follow the existing pattern for CRUD operations

### 4. Add Services
- Implement business logic in `internal/services/`
- Handle validation, business rules, and data processing

### 5. Create Controllers
- Add HTTP handlers in `internal/controllers/`
- Handle request parsing, validation, and response formatting

### 6. Setup Routes
- Add your API endpoints in `internal/routes/routes.go`
- Group related routes together for better organization

### 7. Test Your API
- Use tools like Postman or curl to test your endpoints
- Start with basic CRUD operations
- Add authentication and authorization as needed

## 🚀 Quick Start Commands

```bash
# After adding new models
go run cmd/go-boilerplate/main.go

# Test your API
curl http://localhost:8080/health
curl http://localhost:8080/api/products
curl http://localhost:8080/api/posts

# Build for production
go build -o bin/app cmd/go-boilerplate/main.go
```

## 💡 Tips for Success

1. **Start Simple**: Begin with basic CRUD operations before adding complex features
2. **Follow Patterns**: Use the existing code structure as a guide
3. **Test Incrementally**: Test each endpoint as you build it
4. **Use Migrations**: Let GORM handle database schema changes automatically
5. **Keep It Clean**: Maintain the separation of concerns (models, repos, services, controllers)

Remember: This boilerplate is designed to be simple and educational. Start with what you need and add complexity gradually!
