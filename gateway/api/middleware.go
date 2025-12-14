package api

import (
	"assessment.com/gateway/app"
	"assessment.com/gateway/models"
	"assessment.com/gateway/utils"
	l "assessment.com/gateway/utils/logger"
	"github.com/gofiber/fiber/v2"
)

var(
	response models.GeneralResponse
	INVALID_REQUEST = "invalid request"

)


func accMiddleware(c *fiber.Ctx) error {

	accPIN := c.Get("Authorization")

	if accPIN == "" {
		remark := INVALID_REQUEST
		l.Log.Error(l.Fields{
			"error": remark,
			"ip":    c.IP(),
		}, nil, remark)

		response.Remark = remark
		response.Status = STATUS_NOK
		c.Status(fiber.StatusBadRequest)
		return c.JSON(response)
	}

	accountNo, pin, err := utils.AccPINSplitter(accPIN)

	if err != nil {
		remark := INVALID_REQUEST
		l.Log.Error(l.Fields{
			"error": remark,
			"ip":    c.IP(),
		}, nil, remark)

		response.Remark = remark
		response.Status = STATUS_NOK
		c.Status(fiber.StatusBadRequest)
		return c.JSON(response)
	}

	remark, err := app.ValidateAccount(accountNo, pin)

	if err != nil {
		l.Log.Error(l.Fields{
			"error":  remark,
			"accPIN": accPIN,
		}, nil, remark)

		response.Remark = remark
		response.Status = STATUS_NOK
		c.Status(fiber.StatusForbidden)
		return c.JSON(response)
	}

	return c.Next()
}