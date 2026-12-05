package translatable

import (
	"context"
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	auth "github.com/nicolasbonnici/gorest/auth"
	"github.com/nicolasbonnici/gorest/crud"
	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/query"
)

type TranslatableHooks struct {
	db     database.Database
	config *Config
}

func NewTranslatableHooks(db database.Database, config *Config) *TranslatableHooks {
	return &TranslatableHooks{
		db:     db,
		config: config,
	}
}

func (h *TranslatableHooks) CreateHook(c fiber.Ctx, dto TranslatableCreateDTO, model *Translatable) error {
	if _, err := uuid.Parse(dto.TranslatableID); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "translatable_id must be a valid UUID")
	}

	if !h.config.IsAllowedType(dto.Translatable) {
		return fiber.NewError(fiber.StatusBadRequest, "translatable type is not allowed")
	}

	if !h.config.IsSupportedLocale(dto.Locale) {
		return fiber.NewError(fiber.StatusBadRequest, "locale is not supported")
	}

	content := strings.TrimSpace(dto.Content)
	if content == "" {
		return fiber.NewError(fiber.StatusBadRequest, "content cannot be empty")
	}

	if len(content) > h.config.MaxContentLength {
		return fiber.NewError(fiber.StatusBadRequest, "content exceeds maximum length")
	}

	model.Content = sanitizeContent(content)

	userID := getUserIDFromFiberContext(c)
	if userID != nil {
		model.UserID = userID
	}

	return nil
}

func (h *TranslatableHooks) UpdateHook(c fiber.Ctx, dto TranslatableUpdateDTO, model *Translatable) error {
	if !h.config.IsSupportedLocale(dto.Locale) {
		return fiber.NewError(fiber.StatusBadRequest, "locale is not supported")
	}

	content := strings.TrimSpace(dto.Content)
	if content == "" {
		return fiber.NewError(fiber.StatusBadRequest, "content cannot be empty")
	}

	if len(content) > h.config.MaxContentLength {
		return fiber.NewError(fiber.StatusBadRequest, "content exceeds maximum length")
	}

	model.Content = sanitizeContent(content)

	id := c.Params("id")
	ctx := auth.Context(c)
	userID := getUserIDFromFiberContext(c)

	existing, err := h.getTranslatable(ctx, id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Translation not found")
	}

	if userID != nil && existing.UserID != nil && *existing.UserID != *userID {
		return fiber.NewError(fiber.StatusForbidden, "You can only update your own translations")
	}

	return nil
}

func (h *TranslatableHooks) DeleteHook(c fiber.Ctx, id any) error {
	ctx := auth.Context(c)
	userID := getUserIDFromFiberContext(c)

	existing, err := h.getTranslatable(ctx, id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Translation not found")
	}

	if userID != nil && existing.UserID != nil && *existing.UserID != *userID {
		return fiber.NewError(fiber.StatusForbidden, "You can only delete your own translations")
	}

	return nil
}

func (h *TranslatableHooks) GetByIDHook(c fiber.Ctx, id any) error {
	return nil
}

func (h *TranslatableHooks) GetAllHook(c fiber.Ctx, conditions *[]query.Condition, orderBy *[]crud.OrderByClause) error {
	return nil
}

func (h *TranslatableHooks) getTranslatable(ctx context.Context, id any) (*Translatable, error) {
	idStr, ok := id.(string)
	if !ok {
		return nil, errors.New("invalid ID type")
	}

	idUUID, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	sql, args, err := query.New(h.db.Dialect()).
		Select(translationColumns...).
		From((Translatable{}).TableName()).
		Where(query.Eq("id", idUUID)).
		Limit(1).
		Build()
	if err != nil {
		return nil, err
	}

	t, err := scanTranslatable(h.db.QueryRow(ctx, sql, args...))
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func getUserIDFromFiberContext(c fiber.Ctx) *uuid.UUID {
	user := auth.GetAuthenticatedUser(c)
	if user == nil {
		return nil
	}

	userUUID, err := uuid.Parse(user.UserID)
	if err != nil {
		return nil
	}

	return &userUUID
}
