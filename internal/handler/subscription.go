package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"subscription-service/internal/model"
	"subscription-service/internal/repository"
)

type Handler struct {
	repo *repository.SubscriptionRepo
	log  *logrus.Logger
}

func New(repo *repository.SubscriptionRepo, log *logrus.Logger) *Handler {
	return &Handler{repo: repo, log: log}
}

// Create godoc
// @Summary Создать подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param input body model.CreateSubscriptionInput true "Данные подписки"
// @Success 201 {object} model.Subscription
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions [post]
func (h *Handler) Create(c *gin.Context) {
	var input model.CreateSubscriptionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.WithError(err).Warn("невалидный запрос на создание подписки")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Проверяем, что дата начала не позже даты окончания
	if input.EndDate != nil && !input.EndDate.IsZero() {
		if input.EndDate.Before(input.StartDate.Time) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "дата окончания не может быть раньше даты начала"})
			return
		}
	}

	sub, err := h.repo.Create(input)
	if err != nil {
		h.log.WithError(err).Error("ошибка при создании подписки")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка сервера"})
		return
	}

	h.log.Infof("создана подписка %s для пользователя %s", sub.ID, sub.UserID)
	c.JSON(http.StatusCreated, sub)
}

// GetByID godoc
// @Summary Получить подписку по ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "UUID подписки"
// @Success 200 {object} model.Subscription
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /subscriptions/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный UUID"})
		return
	}

	sub, err := h.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "подписка не найдена"})
			return
		}
		h.log.WithError(err).Errorf("ошибка при получении подписки %s", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка сервера"})
		return
	}

	c.JSON(http.StatusOK, sub)
}

// List godoc
// @Summary Список подписок
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "UUID пользователя"
// @Param page    query int    false "Страница (по умолчанию 1)"
// @Param per_page query int   false "Записей на странице (по умолчанию 20)"
// @Success 200 {array} model.Subscription
// @Failure 400 {object} map[string]string
// @Router /subscriptions [get]
func (h *Handler) List(c *gin.Context) {
	filter := model.ListFilter{
		Page:    1,
		PerPage: 20,
	}

	if v := c.Query("user_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный user_id"})
			return
		}
		filter.UserID = &id
	}

	if v := c.Query("page"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный номер страницы"})
			return
		}
		filter.Page = p
	}

	if v := c.Query("per_page"); v != "" {
		pp, err := strconv.Atoi(v)
		if err != nil || pp < 1 || pp > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "per_page должен быть от 1 до 100"})
			return
		}
		filter.PerPage = pp
	}

	subs, err := h.repo.List(filter)
	if err != nil {
		h.log.WithError(err).Error("ошибка при получении списка подписок")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка сервера"})
		return
	}

	if subs == nil {
		subs = []model.Subscription{}
	}

	c.JSON(http.StatusOK, subs)
}

// Update godoc
// @Summary Обновить подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "UUID подписки"
// @Param input body model.UpdateSubscriptionInput true "Обновляемые поля"
// @Success 200 {object} model.Subscription
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный UUID"})
		return
	}

	var input model.UpdateSubscriptionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Проверяем даты если оба поля переданы
	if input.StartDate != nil && input.EndDate != nil {
		if input.EndDate.Before(input.StartDate.Time) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "дата окончания не может быть раньше даты начала"})
			return
		}
	}

	sub, err := h.repo.Update(id, input)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "подписка не найдена"})
			return
		}
		h.log.WithError(err).Errorf("ошибка при обновлении подписки %s", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка сервера"})
		return
	}

	h.log.Infof("обновлена подписка %s", id)
	c.JSON(http.StatusOK, sub)
}

// Delete godoc
// @Summary Удалить подписку
// @Tags subscriptions
// @Param id path string true "UUID подписки"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /subscriptions/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный UUID"})
		return
	}

	if err := h.repo.Delete(id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "подписка не найдена"})
			return
		}
		h.log.WithError(err).Errorf("ошибка при удалении подписки %s", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка сервера"})
		return
	}

	h.log.Infof("удалена подписка %s", id)
	c.Status(http.StatusNoContent)
}

// GetTotal godoc
// @Summary Суммарная стоимость подписок за период
// @Tags subscriptions
// @Produce json
// @Param from         query string false "Начало периода (MM-YYYY)"
// @Param to           query string false "Конец периода (MM-YYYY)"
// @Param user_id      query string false "Фильтр по UUID пользователя"
// @Param service_name query string false "Фильтр по названию сервиса"
// @Success 200 {object} model.TotalCostResponse
// @Failure 400 {object} map[string]string
// @Router /subscriptions/total [get]
func (h *Handler) GetTotal(c *gin.Context) {
	fromStr := c.Query("from")
	toStr := c.Query("to")

	if fromStr == "" || toStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "параметры from и to обязательны (формат MM-YYYY)"})
		return
	}

	from, err := model.ParseMonthYear(fromStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный формат from: " + err.Error()})
		return
	}

	to, err := model.ParseMonthYear(toStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный формат to: " + err.Error()})
		return
	}

	if to.Before(from.Time) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "дата to не может быть раньше from"})
		return
	}

	filter := model.TotalFilter{
		From: from,
		To:   to,
	}

	if v := c.Query("user_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный user_id"})
			return
		}
		filter.UserID = &id
	}

	if v := c.Query("service_name"); v != "" {
		filter.ServiceName = &v
	}

	subs, err := h.repo.GetForTotal(filter)
	if err != nil {
		h.log.WithError(err).Error("ошибка при подсчёте суммы подписок")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка сервера"})
		return
	}

	// Считаем стоимость с учётом пересечения с запрошенным периодом
	total := 0
	for _, sub := range subs {
		// Начало активности подписки в рамках периода
		activeFrom := from
		if sub.StartDate.After(from.Time) {
			activeFrom = sub.StartDate
		}

		// Конец активности подписки в рамках периода
		activeTo := to
		if sub.EndDate != nil && sub.EndDate.Before(to.Time) {
			activeTo = *sub.EndDate
		}

		months := model.MonthsBetween(activeFrom, activeTo)
		total += sub.Price * months
	}

	h.log.Infof("подсчитана сумма подписок за период %s-%s: %d руб.", fromStr, toStr, total)

	c.JSON(http.StatusOK, model.TotalCostResponse{
		Total:    total,
		Currency: "RUB",
		From:     fromStr,
		To:       toStr,
	})
}
