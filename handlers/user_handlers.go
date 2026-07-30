package handlers

import (
	"myfiberapp/data"
	"myfiberapp/models"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

func GetUsers(c fiber.Ctx) error {
	return c.JSON(data.Users)
}

func GetUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}

	for _, user := range data.Users {
		if user.ID == id {
			return c.JSON(user)
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "User not found",
	})
}

func CreateUser(c fiber.Ctx) error {
	var user models.User

	if err := c.Bind().Body(&user); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	user.ID = len(data.Users) + 1

	data.Users = append(data.Users, user)

	return c.Status(201).JSON(user)
}

func UpdateUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}

	var updatedUser models.User

	if err := c.Bind().Body(&updatedUser); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	for i := range data.Users {
		if data.Users[i].ID == id {
			updatedUser.ID = id
			data.Users[i] = updatedUser

			return c.JSON(fiber.Map{
				"message": "User updated successfully",
				"user":    data.Users[i],
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "User not found",
	})
}

func PatchUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}

	var patch models.UserPatch

	if err := c.Bind().Body(&patch); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	for i := range data.Users {
		if data.Users[i].ID == id {

			if patch.Name != nil {
				data.Users[i].Name = *patch.Name
			}

			if patch.Address != nil {
				data.Users[i].Address = *patch.Address
			}

			if patch.Age != nil {
				data.Users[i].Age = *patch.Age
			}

			if patch.Height != nil {
				data.Users[i].Height = *patch.Height
			}

			return c.JSON(fiber.Map{
				"message": "User updated successfully",
				"user":    data.Users[i],
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "User not found",
	})
}

func DeleteUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}

	for i, user := range data.Users {
		if user.ID == id {

			data.Users = append(
				data.Users[:i],
				data.Users[i+1:]...,
			)

			return c.JSON(fiber.Map{
				"message": "User deleted successfully",
				"id":      user.ID,
			})
		}
	}

	return c.Status(404).JSON(fiber.Map{
		"error": "User not found",
	})
}
