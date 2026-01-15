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

type RevealedDoor struct {
	Row     int  `json:"row"`
	Col     int  `json:"col"`
	Outcome byte `json:"outcome"`
}

type UpdateRequest struct {
	Revealed  []RevealedDoor `json:"revealed"`
	Increment uint32         `json:"increment,omitempty"`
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
	if len(req.Revealed) != pattern.NDoors {
		return server.NewHTTPValidationError("must provide 12 doors")
	}

	var outcomes [pattern.NDoors]byte
	seen := make(map[int]struct{}, len(req.Revealed))
	for _, r := range req.Revealed {
		if r.Row < 1 || r.Row > pattern.ROWS || r.Col < 1 || r.Col > pattern.COLS {
			return server.NewHTTPValidationError("invalid row/col")
		}
		if r.Outcome < pattern.Diamond || r.Outcome > pattern.Silver {
			return server.NewHTTPValidationError("invalid outcome")
		}
		doorIdx := (r.Row-1)*pattern.COLS + (r.Col - 1)
		if _, ok := seen[doorIdx]; ok {
			return server.NewHTTPValidationError("duplicated door")
		}
		seen[doorIdx] = struct{}{}
		outcomes[doorIdx] = r.Outcome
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
