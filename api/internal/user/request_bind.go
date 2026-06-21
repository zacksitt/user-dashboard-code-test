package user

import (
	"encoding/json"
	"errors"

	"github.com/gin-gonic/gin"

	"user-dashboard/api/internal/platform/util"
)

func bindCreateRequest(c *gin.Context) (CreateRequest, error) {
	raw, err := parseJSONBody(c)
	if err != nil {
		return CreateRequest{}, err
	}

	nameRaw, err := requireStringField(raw, "name", true)
	if err != nil {
		return CreateRequest{}, err
	}
	emailRaw, err := requireStringField(raw, "email", true)
	if err != nil {
		return CreateRequest{}, err
	}
	password, err := requireStringField(raw, "password", true)
	if err != nil {
		return CreateRequest{}, err
	}

	name, err := util.PrepareName(nameRaw)
	if err != nil {
		return CreateRequest{}, err
	}
	email, err := util.PrepareEmail(emailRaw)
	if err != nil {
		return CreateRequest{}, err
	}
	if err := util.ValidatePassword(password); err != nil {
		return CreateRequest{}, err
	}

	return CreateRequest{
		Name:     name,
		Email:    email,
		Password: password,
	}, nil
}

func bindUpdateRequest(c *gin.Context) (UpdateRequest, error) {
	raw, err := parseJSONBody(c)
	if err != nil {
		return UpdateRequest{}, err
	}

	nameRaw, err := requireStringField(raw, "name", true)
	if err != nil {
		return UpdateRequest{}, err
	}
	emailRaw, err := requireStringField(raw, "email", true)
	if err != nil {
		return UpdateRequest{}, err
	}

	name, err := util.PrepareName(nameRaw)
	if err != nil {
		return UpdateRequest{}, err
	}
	email, err := util.PrepareEmail(emailRaw)
	if err != nil {
		return UpdateRequest{}, err
	}

	req := UpdateRequest{Name: name, Email: email}

	if passwordRaw, ok := raw["password"]; ok && string(passwordRaw) != "null" {
		password, err := requireStringValue(passwordRaw, "password")
		if err != nil {
			return UpdateRequest{}, err
		}
		if password != "" {
			if err := util.ValidatePassword(password); err != nil {
				return UpdateRequest{}, err
			}
			req.Password = &password
		}
	}

	if roleRaw, ok := raw["role"]; ok && string(roleRaw) != "null" {
		var role Role
		if err := json.Unmarshal(roleRaw, &role); err != nil {
			return UpdateRequest{}, util.ValidationError{Message: "invalid role"}
		}
		if role != RoleAdmin && role != RoleSuperAdmin {
			return UpdateRequest{}, util.ValidationError{Message: "invalid role"}
		}
		req.Role = &role
	}

	return req, nil
}

func parseJSONBody(c *gin.Context) (map[string]json.RawMessage, error) {
	var raw map[string]json.RawMessage
	if err := c.ShouldBindJSON(&raw); err != nil {
		return nil, err
	}
	return raw, nil
}

func requireStringField(raw map[string]json.RawMessage, field string, required bool) (string, error) {
	val, ok := raw[field]
	if !ok || string(val) == "null" {
		if required {
			return "", fieldRequiredError(field)
		}
		return "", nil
	}
	return requireStringValue(val, field)
}

func requireStringValue(raw json.RawMessage, field string) (string, error) {
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", fieldTypeError(field)
	}
	return value, nil
}

func fieldRequiredError(field string) error {
	switch field {
	case "name":
		return util.ValidationError{Message: "name is required"}
	case "email":
		return util.ValidationError{Message: "email is required"}
	case "password":
		return util.ValidationError{Message: "password is required"}
	default:
		return util.ValidationError{Message: "validation failed"}
	}
}

func fieldTypeError(field string) error {
	switch field {
	case "name":
		return util.ValidationError{Message: "name contains invalid characters"}
	case "email":
		return util.ValidationError{Message: "email contains invalid characters"}
	case "password":
		return util.ValidationError{Message: "password contains invalid characters"}
	default:
		return util.ValidationError{Message: "validation failed"}
	}
}

func validationErrorFromBind(err error) (util.ValidationError, bool) {
	var valErr util.ValidationError
	if errors.As(err, &valErr) {
		return valErr, true
	}
	return util.ValidationError{}, false
}

func validationMessage(err error) string {
	msg := err.Error()
	switch {
	case contains(msg, "Name"):
		return "name must be between 1 and 100 characters"
	case contains(msg, "Email"):
		if contains(msg, "email") {
			return "email must be a valid email address"
		}
		return "email must be between 3 and 100 characters"
	case contains(msg, "Password"):
		return "password must be at least 8 characters"
	default:
		return "validation failed"
	}
}
