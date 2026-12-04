package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"stockflow/backend/model"
	"stockflow/backend/service"
)

type IOrderHandler interface {
	List(c *gin.Context)
	Create(c *gin.Context)
	Get(c *gin.Context)
	Cancel(c *gin.Context)
}

type orderHandler struct {
	svc service.IOrderService
}

func NewOrderHandler(svc service.IOrderService) IOrderHandler {
	return &orderHandler{svc: svc}
}

func (h *orderHandler) List(c *gin.Context) {
	page, err := optionalIntQuery(c, "page")
	if err != nil {
		abortWithError(c, err)
		return
	}
	limit, err := optionalIntQuery(c, "limit")
	if err != nil {
		abortWithError(c, err)
		return
	}

	result, err := h.svc.List(c.Request.Context(), page, limit)
	if err != nil {
		abortWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *orderHandler) Create(c *gin.Context) {
	var input model.CreateOrderInput
	if err := bindJSON(c, &input); err != nil {
		abortWithError(c, err)
		return
	}

	order, err := h.svc.Create(c.Request.Context(), input)
	if err != nil {
		abortWithError(c, err)
		return
	}

	respondData(c, http.StatusCreated, order)
}

func (h *orderHandler) Get(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	order, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		abortWithError(c, err)
		return
	}

	respondData(c, http.StatusOK, order)
}

func (h *orderHandler) Cancel(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}

	order, err := h.svc.Cancel(c.Request.Context(), id)
	if err != nil {
		abortWithError(c, err)
		return
	}

	respondData(c, http.StatusOK, order)
}
