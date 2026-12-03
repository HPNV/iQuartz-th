package delivery

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"stockflow/backend/constant"
	"stockflow/backend/model"
	"stockflow/backend/service"
)

type IProductHandler interface {
	List(c *gin.Context)
	Get(c *gin.Context)
	Create(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
	AdjustStock(c *gin.Context)
	ListMovements(c *gin.Context)
}

type productHandler struct {
	svc service.IProductService
}

func NewProductHandler(svc service.IProductService) IProductHandler {
	return &productHandler{svc: svc}
}

func (h *productHandler) List(c *gin.Context) {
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

	result, err := h.svc.List(c.Request.Context(), c.Query("search"), page, limit)
	if err != nil {
		abortWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *productHandler) Get(c *gin.Context) {
	id, ok := productIDParam(c)
	if !ok {
		return
	}

	product, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		abortWithError(c, err)
		return
	}

	respondData(c, http.StatusOK, product)
}

func (h *productHandler) Create(c *gin.Context) {
	var input model.CreateProductInput
	if err := bindJSON(c, &input); err != nil {
		abortWithError(c, err)
		return
	}

	product, err := h.svc.Create(c.Request.Context(), input)
	if err != nil {
		abortWithError(c, err)
		return
	}

	respondData(c, http.StatusCreated, product)
}

func (h *productHandler) Update(c *gin.Context) {
	id, ok := productIDParam(c)
	if !ok {
		return
	}

	var input model.UpdateProductInput
	if err := bindJSON(c, &input); err != nil {
		abortWithError(c, err)
		return
	}

	product, err := h.svc.Update(c.Request.Context(), id, input)
	if err != nil {
		abortWithError(c, err)
		return
	}

	respondData(c, http.StatusOK, product)
}

func (h *productHandler) Delete(c *gin.Context) {
	id, ok := productIDParam(c)
	if !ok {
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		abortWithError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *productHandler) AdjustStock(c *gin.Context) {
	id, ok := productIDParam(c)
	if !ok {
		return
	}

	var input model.AdjustStockInput
	if err := bindJSON(c, &input); err != nil {
		abortWithError(c, err)
		return
	}

	result, err := h.svc.AdjustStock(c.Request.Context(), id, input)
	if err != nil {
		abortWithError(c, err)
		return
	}

	respondData(c, http.StatusOK, result)
}

func (h *productHandler) ListMovements(c *gin.Context) {
	id, ok := productIDParam(c)
	if !ok {
		return
	}

	movements, err := h.svc.ListMovements(c.Request.Context(), id)
	if err != nil {
		abortWithError(c, err)
		return
	}
	if movements == nil {
		movements = []model.StockMovement{}
	}

	respondData(c, http.StatusOK, movements)
}

func productIDParam(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		abortWithError(c, constant.BadRequest(constant.CodeValidation, "id must be a positive integer"))
		return 0, false
	}

	return id, true
}

func optionalIntQuery(c *gin.Context, name string) (int, error) {
	raw := c.Query(name)
	if raw == "" {
		return 0, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0, constant.Validation(map[string]any{name: "must be a non-negative integer"})
	}

	return value, nil
}
