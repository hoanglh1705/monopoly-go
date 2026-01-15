package patterns

import (
	"net/http"

	"monopoly-go/internal/service/pattern"
	"monopoly-go/internal/util/server"

	"github.com/labstack/echo/v4"
)

type HTTP struct {
	store *pattern.Store
}

type UpdateRequest struct {
	Revealed  []pattern.RevealedDoor `json:"revealed"`
	Increment uint32                `json:"increment,omitempty"`
}

type UpdateResponse struct {
	PatternID int    `json:"pattern_id"`
	NewWeight uint32 `json:"new_weight"`
}

func NewHTTP(eg *echo.Group) {
	store, err := pattern.GetStore()
	if err != nil {
		panic(err)
	}
	h := HTTP{store: store}
	eg.POST("/update", h.update)
}

func (h *HTTP) update(c echo.Context) error {
	var req UpdateRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	outcomes, err := h.store.OutcomesFromRevealedDoors(req.Revealed)
	if err != nil {
		return server.NewHTTPValidationError(err.Error())
	}

	pid, newWeight, err := h.store.UpdateWeight(outcomes, req.Increment)
	if err != nil {
		return server.NewHTTPError(http.StatusBadRequest, server.GenericErrorType, err.Error())
	}

	return c.JSON(http.StatusOK, UpdateResponse{
		PatternID: pid,
		NewWeight: newWeight,
	})
}
