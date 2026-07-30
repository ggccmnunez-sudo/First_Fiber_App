// package main
    
// import (
// 	"strconv"

// 	"github.com/gofiber/fiber/v3"
// )
// //Types
// type User struct {
// 	ID      int     `json:"id"`
// 	Name    string  `json:"name"`
// 	Address string  `json:"address"`
// 	Age     int     `json:"age"`
// 	Height  float32 `json:"height"`
// }
// //fixture
// var users = []User{
// 	{
// 		ID:      1,
// 		Name:    "Marvin",
// 		Address: "Mabolo, Cebu City",
// 		Age:     22,
// 		Height:  157,
// 	},

// 	{
// 		ID:      2,
// 		Name:    "Denji",
// 		Address: "Mandaue, Cebu City",
// 		Age:     23,
// 		Height:  167,
// 	},
// }

// // create nullable fields
// type UserPatch struct {
// 	Name    *string  `json:"name"`
// 	Address *string  `json:"address"`
// 	Age     *int     `json:"age"`
// 	Height  *float32 `json:"height"`
// }

// //Handler separate packages
// func main() {
// 	//Pabilin ang fiber
// 	app := fiber.New()
// 	app.Get("/users", func(c fiber.Ctx) error {
// 		return c.JSON(users)

// 	})

// 	//http://127.0.0.1:3000/users/id
// 	app.Get("/users/:id", func(c fiber.Ctx) error {
// 		id, err := strconv.Atoi(c.Params("id")) // strconv.Atoi convert string route parameters into integer values.
// 		if err != nil {
// 			return c.Status(400).JSON(fiber.Map{
// 				"error": "Invalid ID",
// 			})
// 		}

// 		//for _ is index 0, 1 and it means ignore the indexes
// 		for _, users := range users {
// 			if users.ID == id {
// 				return c.JSON(users)

// 			}
// 		}

// 		return c.Status(404).JSON(fiber.Map{
// 			"error": "Invalid request",
// 		})

// 	})

// 	app.Post("/users", func(c fiber.Ctx) error {
// 		var user User

// 		if err := c.Bind().Body(&user); err != nil {
// 			return c.Status(400).JSON(fiber.Map{
// 				"error": "Invalid request body",
// 			})

// 		}

// 		// Generate new ID
// 		user.ID = len(users) + 1

// 		// Add user to in-memory slice
// 		users = append(users, user)
// 		return c.JSON(user)
// 	})

// 	app.Put("/users/:id", func(c fiber.Ctx) error {
// 		id, err := strconv.Atoi(c.Params("id"))
// 		if err != nil {
// 			return c.Status(400).JSON(fiber.Map{
// 				"error": "Invalid ID",
// 			})
// 		}

// 		var updatedUser User

// 		if err := c.Bind().Body(&updatedUser); err != nil {
// 			return c.Status(400).JSON(fiber.Map{
// 				"error": "Invalid request body",
// 			})
// 		}

// 		for i := range users {
// 			if users[i].ID == id {
// 				updatedUser.ID = id
// 				users[i] = updatedUser

// 				return c.JSON(fiber.Map{
// 					"error": "User updated Successfully",
// 					"users": users[i],
// 				})
// 			}

// 		}
// 		return c.JSON(fiber.Map{
// 			"error:": "Users not found",
// 		})

// 	})

// 	app.Patch("/users/:id", func(c fiber.Ctx) error {
// 		id, err := strconv.Atoi(c.Params("id"))

// 		if err != nil {
// 			return c.Status(400).JSON(fiber.Map{
// 				"error": "Invalid ID",
// 			})
// 		}

// 		var patch UserPatch

// 		if err := c.Bind().Body(&patch); err != nil {
// 			return c.Status(400).JSON(fiber.Map{
// 				"error": "Invalid request body",
// 			})
// 		}
// 		// with index only not pair with values
// 		for i := range users {
// 			if users[i].ID == id {

// 				if patch.Name != nil {
// 					users[i].Name = *patch.Name
// 				}

// 				if patch.Address != nil {
// 					users[i].Address = *patch.Address
// 				}

// 				if patch.Age != nil {
// 					users[i].Age = *patch.Age
// 				}

// 				if patch.Height != nil {
// 					users[i].Height = *patch.Height
// 				}

// 				return c.JSON(fiber.Map{
// 					"message": "User updated successfully",
// 					"user":    users[i],
// 				})
// 			}
// 		}

// 		return c.Status(404).JSON(fiber.Map{
// 			"error": "User not found",
// 		})
// 	})

// 	app.Delete("/users/:id", func(c fiber.Ctx) error {
// 		id, err := strconv.Atoi(c.Params("id"))

// 		if err != nil {
// 			return c.Status(400).JSON(fiber.Map{
// 				"error": "Invalid ID",
// 			})
// 		}

// 		//for i, with comma, gives you the index and the value
// 		for i, user := range users {
// 			if user.ID == id {

// 				users = append(users[:i], users[i+1:]...)

// 				return c.JSON(fiber.Map{
// 					"message": "User deleted successfully",
// 					"id":      id,
// 				})
// 			}
// 		}

// 		return c.Status(404).JSON(fiber.Map{
// 			"error": "User not found",
// 		})
// 	})
// 	app.Listen(":3000")

// }
