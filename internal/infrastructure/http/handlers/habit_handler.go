package handlers

import (
	"healthy-habits-api/internal/core/domain"
	"healthy-habits-api/internal/core/ports"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type HabitHandler struct {
	service ports.HabitService
}

func NewHabitHandler(s ports.HabitService) *HabitHandler {
	return &HabitHandler{s}
}

func (h *HabitHandler) GetAll(c *fiber.Ctx) error {
	habits, err := h.service.GetAll()

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(habits)
}

func (h *HabitHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	habit, err := h.service.GetByID(uint(id))

	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(habit)
}

func (h *HabitHandler) Create(c *fiber.Ctx) error {
	var habit domain.Habit

	if err := c.BodyParser(&habit); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.Create(habit); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(201)
}

func (h *HabitHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	if err := h.service.Delete(uint(id)); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(204)
}
