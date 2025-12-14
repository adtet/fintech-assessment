package api

import (
	"assessment.com/gateway/app"
	"assessment.com/gateway/models"
	l "assessment.com/gateway/utils/logger"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var (
	validate       = validator.New()
	RESPONSE_ERROR = "invalid session"
	STATUS_NOK     = "NOK"
	STATUS_OK      = "OK"
)

func validateRequest(c *fiber.Ctx, request interface{}) (err error) {
	if err = c.BodyParser(&request); err != nil {
		remark := "failed to parse request body to struct"
		l.Log.Error(l.Fields{
			"error":      err.Error(),
			"ip_address": c.IP(),
		}, nil, remark)
		return
	}

	if err = validate.Struct(request); err != nil {
		remark := "request validation failed"
		l.Log.Error(l.Fields{
			"error":      err.Error(),
			"ip_address": c.IP(),
		}, nil, remark)
		return
	}
	return
}

func daftar(c *fiber.Ctx) (err error) {
	var request models.RequestDaftar
	var response models.ResponseDaftar

	err = validateRequest(c, &request)
	if err != nil {
		response.Status = STATUS_NOK
		response.Remark = err.Error()

		c.Status(fiber.StatusBadRequest)
		return c.JSON(response)
	}

	account, status, err := app.Daftar(request)

	if err != nil {

		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, request, status)

		response.Status = status
		response.Remark = err.Error()
		response.Data = models.AccountNo{}
		c.Status(400)
		return c.JSON(response)
	}

	response.Status = status
	response.Remark = "Success Daftar"
	response.Data = account

	return c.JSON(response)
}

func topup(c *fiber.Ctx) (err error) {
	var request models.RequestTopup
	var response models.GeneralResponse

	err = validateRequest(c, &request)
	if err != nil {
		response.Status = STATUS_NOK
		response.Remark = err.Error()

		c.Status(fiber.StatusBadRequest)
		return c.JSON(response)
	}

	remark, status, err := app.Topup(request)
	response.Remark = remark
	response.Status = status

	if err != nil {
		c.Status(fiber.StatusBadRequest)
		return c.JSON(response)
	}

	return c.JSON(response)
}

func withdraw(c *fiber.Ctx) (err error) {
	var request models.RequestWithDraw
	var response models.GeneralResponse

	err = validateRequest(c, &request)
	if err != nil {
		response.Status = STATUS_NOK
		response.Remark = err.Error()

		c.Status(fiber.StatusBadRequest)
		return c.JSON(response)
	}

	remark, status, err := app.WithDraw(request)
	response.Status = status
	response.Remark = remark

	if err != nil {
		c.Status(fiber.StatusBadRequest)
		return c.JSON(response)
	}

	return c.JSON(response)
}

func getAccount(c *fiber.Ctx) (err error) {
	var response models.ResponseAccount
	accountNo := c.Query("account_no")

	data, remark, status, err := app.GetAccount(accountNo)
	response.Data = data
	response.Remark = remark
	response.Status = status

	if err != nil {
		c.Status(fiber.StatusBadRequest)
		return c.JSON(response)
	}

	return c.JSON(response)
}

func Start(address string) (server *fiber.App) {
	server = fiber.New()

	user := server.Group("/user")
	transaction := server.Group("/transaction", accMiddleware)
	account := server.Group("/account",accMiddleware)
	// // info := server.Group("/info", pinMiddleware)

	user.Post("/daftar", daftar)

	transaction.Post("/topup", topup)
	transaction.Post("/withdraw", withdraw)

	account.Get("/", getAccount)

	err := server.Listen(address)
	if err != nil {
		panic(err)
	}
	return

}
