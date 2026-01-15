package predict

import (
	"errors"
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

type PredictRequest struct {
	Revealed []RevealedDoor `json:"revealed"`
}

type DoorPrediction struct {
	DoorIdx  int     `json:"door_idx"`
	Row      int     `json:"row"`
	Col      int     `json:"col"`
	PDiamond float64 `json:"p_diamond"`
	PSilver  float64 `json:"p_silver"`
}

type Recommendation struct {
	DoorIdx  int     `json:"door_idx"`
	Row      int     `json:"row"`
	Col      int     `json:"col"`
	PDiamond float64 `json:"p_diamond"`
	PSilver  float64 `json:"p_silver"`
}

type PredictResponse struct {
	MatchedCount   int              `json:"matched_count,omitempty"`
	TotalWeight    uint64           `json:"total_weight"`
	Doors          []DoorPrediction `json:"doors"`
	Recommendation Recommendation   `json:"recommendation"`
}

func NewHTTP(eg *echo.Group) {
	store, err := pattern.GetStore()
	if err != nil {
		panic(err)
	}
	h := HTTP{store: store}
	eg.POST("", h.predict)
}

func (h *HTTP) predict(c echo.Context) error {
	var req PredictRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if len(req.Revealed) >= pattern.NDoors {
		return server.NewHTTPValidationError("too many revealed doors")
	}

	revealed := make([]pattern.Revealed, 0, len(req.Revealed))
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
		revealed = append(revealed, pattern.Revealed{
			DoorIdx: doorIdx,
			Outcome: r.Outcome,
		})
	}

	result, err := h.store.Predict(revealed)
	if err != nil {
		if errors.Is(err, pattern.ErrNoMatchingPatterns) {
			return server.NewHTTPError(http.StatusConflict, server.GenericErrorType, err.Error())
		}
		return err
	}

	doors := make([]DoorPrediction, 0, len(result.Doors))
	for _, d := range result.Doors {
		row := d.DoorIdx/pattern.COLS + 1
		col := d.DoorIdx%pattern.COLS + 1
		doors = append(doors, DoorPrediction{
			DoorIdx:  d.DoorIdx,
			Row:      row,
			Col:      col,
			PDiamond: d.PDiamond,
			PSilver:  d.PSilver,
		})
	}

	recRow := result.Recommendation.DoorIdx/pattern.COLS + 1
	recCol := result.Recommendation.DoorIdx%pattern.COLS + 1
	res := PredictResponse{
		MatchedCount: result.MatchedCount,
		TotalWeight:  result.TotalWeight,
		Doors:        doors,
		Recommendation: Recommendation{
			DoorIdx:  result.Recommendation.DoorIdx,
			Row:      recRow,
			Col:      recCol,
			PDiamond: result.Recommendation.PDiamond,
			PSilver:  result.Recommendation.PSilver,
		},
	}

	return c.JSON(http.StatusOK, res)
}
