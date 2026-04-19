package v0

import (
	"blok/internal/controller/http/request"
	"blok/internal/controller/http/response"
	"blok/internal/domain"
	"blok/internal/middleware"
	service_interface "blok/internal/service/interface"
	"blok/pkg/httphelper"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type userController struct {
	uc service_interface.UserUseCase
}

func NewUserController(uc service_interface.UserUseCase) *userController {
	return &userController{uc: uc}
}

// CreateUser godoc
//
// @Summary 	Create User
// @Description Create User
// @Tags 		users
// @Param 		username formData string true "Username"
// @Param 		email formData string true "Email"
// @Param 		password formData string true "Password"
// @Param 		photo formData file false "Photo"
// @Success 	200 {object} response.TokenResponse "success"
// @Router 		/api/v0/users/register [post]
func (h *userController) Register(c *fiber.Ctx) error {
	var req request.RegisterUser

	// Multipart ýa JSON barla
	if c.Get("Content-Type") == "application/json" {
		if err := httphelper.ReadRequestBody(c, &req); err != nil {
			return httphelper.WriteJSONError(c, err)
		}
	} else {
		// multipart/form-data
		req.Username = c.FormValue("username")
		req.Email = c.FormValue("email")
		req.Password = c.FormValue("password")
	}

	// Suraty al
	file, err := c.FormFile("photo")
	if err == nil {
		os.MkdirAll("./uploads/profiles", os.ModePerm)
		uniqueName := uuid.New().String() + "_" + file.Filename // UNIKAL AT!
		if err = c.SaveFile(file, "./uploads/profiles/"+uniqueName); err != nil {
			return httphelper.WriteJSONError(c, err)
		}
		req.UserPhoto = "./uploads/profiles/" + uniqueName
	}
	token, err := h.uc.Register(c.Context(), req.ToDomain())
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(response.TokenResponse{Token: token})
}

// Login godoc
//
// @Summary 	Login
// @Description Login
// @Tags 		users
// @Param 		user 	body 	 request.LoginUser 		true "User"
// @Success 	200 	{object} response.TokenResponse  "success"
// @Router 		/api/v0/users/login [post]
func (h *userController) Login(c *fiber.Ctx) error {
	var req request.LoginUser
	if err := httphelper.ReadRequestBody(c, &req); err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	token, err := h.uc.Login(c.Context(), req.ToDomain())
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(response.TokenResponse{Token: token})
}

// UpdateUser godoc
//
// @Summary     Update User
// @Description Update User
// @Tags        users
// @Security    BearerAuth
// @Param       old_password formData string false "Old Password"
// @Param       new_password formData string false "New Password"
// @Param       username formData string false "Username"
// @Param       email formData string false "Email"
// @Param       photo formData file false "Photo"
// @Success     200
// @Router      /api/v0/users/me [put]
func (h *userController) Update(c *fiber.Ctx) error {
	var req request.UpdateUser

	req.Username = c.FormValue("username")
	req.Email = c.FormValue("email")
	req.OldPassword = c.FormValue("old_password")
	req.NewPassword = c.FormValue("new_password")

	claims := middleware.GetFiberJwtClaims(c)
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	file, err := c.FormFile("photo")
	if err == nil {
		os.MkdirAll("./uploads/profiles", os.ModePerm)
		uniqueName := uuid.New().String() + "_" + file.Filename
		if err = c.SaveFile(file, "./uploads/profiles/"+uniqueName); err != nil {
			return httphelper.WriteJSONError(c, err)
		}
		req.UserPhoto = "./uploads/profiles/" + uniqueName
	}

	err = h.uc.Update(c.Context(), domain.UserID(userID), req.ToDomain())
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.SendStatus(fiber.StatusOK)
}

// DeleteUser godoc
//
// @Summary 	Delete User
// @Description Delete User
// @Tags		users
// @Security	BearerAuth
// @Success 	204
// @Router 		/api/v0/users/me [delete]
func (h *userController) Delete(c *fiber.Ctx) error {
	claims := middleware.GetFiberJwtClaims(c)
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	err = h.uc.Delete(c.Context(), domain.UserID(userID))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// Get godoc
//
// @Summary 	Get
// @Description Get
// @Tags 		users
// @Success 	200 	{object} response.User  "success"
// @Router 		/api/v0/users/me [get]
func (h *userController) Get(c *fiber.Ctx) error {
	claims := middleware.GetFiberJwtClaims(c)
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}
	user, err := h.uc.Get(c.Context(), domain.UserID(userID))
	if err != nil {
		return httphelper.WriteJSONError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(response.UserFromDomain(user))
}
