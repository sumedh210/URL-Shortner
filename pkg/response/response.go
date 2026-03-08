package response

import "github.com/gofiber/fiber/v2"

// Success sends a successful JSON response
func Success(c *fiber.Ctx, data interface{}) error {
    return c.JSON(fiber.Map{
        "success": true,
        "data":    data,
    })
}

// Error sends an error JSON response
func Error(c *fiber.Ctx, statusCode int, message string) error {
    return c.Status(statusCode).JSON(fiber.Map{
        "success": false,
        "error":   message,
    })
}

// Created sends a 201 Created response
func Created(c *fiber.Ctx, data interface{}) error {
    return c.Status(fiber.StatusCreated).JSON(fiber.Map{
        "success": true,
        "data":    data,
    })
}