package handler

import (
	"backend/dto"
	"backend/validators"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

func Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := validators.Validate.Struct(req); err != nil {
		if ve, ok := err.(validator.ValidationErrors); ok {
			errs := make(map[string]string)
			for _, fe := range ve {
				var msg string
				switch fe.Tag() {
				case "required":
					msg = fe.Field() + " is required"
				case "email":
					msg = "Email must be a valid email address"
				case "min":
					msg = fe.Field() + " must be minimum of " + fe.Param() + " characters"
				default:
					msg = fe.Field() + " is invalid"
				}
				fileName := map[string]string{
					"Name":     "name",
					"Email":    "email",
					"Password": "password",
				}
				errs[fileName[fe.Field()]] = msg
			}
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"errors": errs})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "User registered successfully"})
}
