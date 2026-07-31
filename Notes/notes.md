---Important Fiber Context(c)---
---Focus on this----
1. fiber.New()
2. app.Listen()
3. Routes
4. fiber.Ctx
5. c.Params()
6. c.Query()
7. c.Bind().Body()
8. c.JSON()
9. c.Status()
10. Middleware

---HTTP Method / Routes ----
app.Get("/users", GetUsers)
app.Get("/users/:id", GetUser)
app.Post("/users", CreateUser)
app.Put("/users/:id", UpdateUser)
app.Patch("/users/:id", PatchUser)
app.Delete("/users/:id", DeleteUser)

----Fiber Context----
func GetUsers(c fiber.Ctx) error {
    // ...
}

Client
   │
   │ HTTP Request
   ▼
Fiber
   │
   ▼
c (Context)
   │
   ├── Read URL
   ├── Read parameters
   ├── Read request body
   ├── Read headers
   └── Send response

---Returning JSON---
return c.JSON(user) or
return c.JSON(fiber.Map{
    "message": "User found",
    "user": user,
})

---URL Parameters---
app.Get("/users/:id", GetUser)
The :id is a route parameter.
GET /users/5

---Query Parameters---
Query parameters are commonly used for:
    Filtering
    Searching
    Sorting
    Pagination
Example:
    GET /users?name=Marvin
You can get the value:
    name := c.Query("name")
Now:
    name := c.Query("name")

---Request Body---
When a client sends JSON:
    {
    "name": "Marvin",
    "age": 22
    }
You need a struct:
    type User struct{
        Name string `json`:"name",
        Age int `json`:"age"
    }
Bind the body:
    var user User

    if err := c.Bind().Body(&user); err != nil {
        return c.Status(400).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }
Now you can access:
    user.Name
    user.Age

The flow is:
    JSON Request
        ↓
    c.Bind().Body(&user)
        ↓
    Go Struct
        ↓
    user.Name
    user.Age
This is very important for:
    POST
    PUT
    PATCH

---Request and Response---
Request:
Client → Server
The client sends a request.
GET /users/1

You read it using:
c.Params()
c.Query()
c.Get()
c.Bind().Body()

Response:
Server → Client
return c.Status(200).JSON(user)

You send the response using:
c.JSON()
c.Send()
c.SendString()
c.Status()

