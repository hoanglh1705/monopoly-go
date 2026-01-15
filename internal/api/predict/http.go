package predict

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
	var revealedMask [pattern.NDoors]bool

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
		revealedMask[doorIdx] = true
	}

	cand := h.store.MatchCandidates(revealed)
	matchedCount := h.store.CountMatched(cand)
	totalW, diamondW, silverW := h.store.ComputeProbs(cand, revealedMask)
	if totalW == 0 {
		return server.NewHTTPError(http.StatusConflict, server.GenericErrorType, "no matching patterns")
	}

	doors := make([]DoorPrediction, 0, pattern.NDoors-len(req.Revealed))
	bestIdx := -1
	bestPDiamond := -1.0
	bestPSilver := 0.0

	for door := range pattern.NDoors {
		if revealedMask[door] {
			continue
		}
		pDiamond := float64(diamondW[door]) / float64(totalW)
		pSilver := float64(silverW[door]) / float64(totalW)
		row := door/pattern.COLS + 1
		col := door%pattern.COLS + 1

		doors = append(doors, DoorPrediction{
			DoorIdx:  door,
			Row:      row,
			Col:      col,
			PDiamond: pDiamond,
			PSilver:  pSilver,
		})

		if pDiamond > bestPDiamond ||
			(pDiamond == bestPDiamond && (pSilver < bestPSilver || bestIdx == -1)) ||
			(pDiamond == bestPDiamond && pSilver == bestPSilver && door < bestIdx) {
			bestIdx = door
			bestPDiamond = pDiamond
			bestPSilver = pSilver
		}
	}

	recRow := bestIdx/pattern.COLS + 1
	recCol := bestIdx%pattern.COLS + 1
	res := PredictResponse{
		MatchedCount: matchedCount,
		TotalWeight:  totalW,
		Doors:        doors,
		Recommendation: Recommendation{
			DoorIdx:  bestIdx,
			Row:      recRow,
			Col:      recCol,
			PDiamond: bestPDiamond,
			PSilver:  bestPSilver,
		},
	}

	return c.JSON(http.StatusOK, res)
}
