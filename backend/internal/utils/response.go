package utils

import "github.com/gofiber/fiber/v2"

type Response struct {
	Data         any    `json:"data,omitempty,default=\"\""`
	Error        bool   `json:"error,omitempty,default=false"`
	ErrorMessage string `json:"error_message,omitempty,default=\"\""`
}

func FromData(ctx *fiber.Ctx, statusCode int, data any) error {
	ctx.Set("Content-Type", "application/json")
	return ctx.Status(statusCode).
		JSON(Response{
			Data:         data,
			Error:        false,
			ErrorMessage: "",
		})
}

func FromError(ctx *fiber.Ctx, statusCode int, err error) error {
	ctx.Set("Content-Type", "application/json")
	return ctx.Status(statusCode).
		JSON(Response{
			Data:         nil,
			Error:        true,
			ErrorMessage: err.Error(),
		})
}
