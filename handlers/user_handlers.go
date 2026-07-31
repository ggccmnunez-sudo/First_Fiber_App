package handlers

//User Management Program
import (
	"myfiberapp/data"
	"myfiberapp/models"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

func GetUsers(c fiber.Ctx) error {
	var users []models.User

	result := data.DB.Find(&users)
	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": result.Error.Error(),
		})
	}
	return c.JSON(users)
}

func GetUser(c fiber.Ctx) error {
	var users models.User

	// id, err := strconv.Atoi(c.Params("id")) - convert the alphanumeric into integer and ang iya rang dawaton(parameter) kay id which is integer

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}
	//Gorm data.DB.First - gi assign ang result variable sa gorm ug i check niya kung naa bay existing id ug wala i throw niya ang error
	result := data.DB.First(&users, id)

	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})
	}
	//If successful
	return c.JSON(users)
}

func CreateUser(c fiber.Ctx) error {
	var users models.User
	//Take the data from the HTTP request(Bruno request) and put it in my users struct
	//C. - Means current HTTP request and response
	//Bind-Convert incoming json request data into Go values para masabtan ang JSON nag serve as interpreter
	//Body - Kuhaon ang request body ug i bind sa user struct
	if err := c.Bind().Body(&users); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"errors": "Invalid request body",
		})
	}

	// no need to append because the db will just append or add it for you
	// users.ID = len(data.Users) + 1

	// data.Users = append(data.DB.Create(&users,id), users)

	result := data.DB.Create(&users)
	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to create user",
		})

	}
	return c.Status(201).JSON(users)
}

func UpdateUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}

	var updatedUser models.User
	//Bind if dli readable
	if err := c.Bind().Body(&updatedUser); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	var users models.User

	result := data.DB.First(&users, id)

	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	updatedUser.ID = users.ID
	result = data.DB.Save(&updatedUser)
	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to update user",
		})
	}

	return c.JSON(fiber.Map{
		"message": "User updated successfully",
		"user":    updatedUser,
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

	var users models.User

	results := data.DB.First(&users, id)

	if results.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	//users.name gi point siya sa *patch.name
	//Take the string value stored at patch.Name and assign it to users.Name.
	//patch.Name != nil → User did send "name" → update the name, even if it's ""
	//"If the client provided a name, get the actual string from the pointer and update the user's name.
	if patch.Name != nil {
		users.Name = *patch.Name
	}

	if patch.Address != nil {
		users.Address = *patch.Address
	}

	if patch.Age != nil {
		users.Age = *patch.Age
	}
	//patch.Name == nil → User didn't send "name" → don't change the name.
	//patch.Name != nil → User did send "name" → update the name, even if it's "".

	if patch.Height != nil {
		users.Height = *patch.Height
	}

	results = data.DB.Save(&users)
	if results.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to update user",
		})
	}

	return c.JSON(fiber.Map{
		"message": "user updated Succesfully",
		"user":    users,
	})

	// for i := range data.Users {
	// 	if data.Users[i].ID == id {

	// 		if patch.Name != nil {
	// 			data.Users[i].Name = *patch.Name
	// 		}

	// 		if patch.Address != nil {
	// 			data.Users[i].Address = *patch.Address
	// 		}

	// 		if patch.Age != nil {
	// 			data.Users[i].Age = *patch.Age
	// 		}

	// 		if patch.Height != nil {
	// 			data.Users[i].Height = *patch.Height
	// 		}

	// 		return c.JSON(fiber.Map{
	// 			"message": "User updated successfully",
	// 			"user":    data.Users[i],
	// 		})
	// 	}
	// }

}

func DeleteUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid ID",
		})
	}

	var users models.User
	//Find the user
	//pangitaon sa niya and ID if the nag exist ba
	results := data.DB.First(&users, id)
	if results.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})

	}

	//Delete the User
	results = data.DB.Delete(&users)

	if results.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}
	return c.JSON(fiber.Map{
		"message": "user deleted Succesfully",
		"user":    users,
	})

}
