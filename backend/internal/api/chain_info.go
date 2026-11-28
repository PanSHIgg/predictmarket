package api

import (
	"net/http"
	"strconv"
	"time"
)

type chainInfo struct {
	ChainID          int64     `json:"chainId"`
	ConfirmedBlock   string    `json:"confirmedBlock"`
	ConfirmedHash    string    `json:"confirmedHash"`
	ConfirmedTime    time.Time `json:"confirmedTime"`
	MockUSD          string    `json:"mockUsd"`
	OptimisticOracle string    `json:"optimisticOracle"`
	Voting           string    `json:"voting"`
}

func (s *Server) chainInfo(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	a, err := s.confirmed(ctx, s.db.Pool)
	if err != nil {
		return err
	}
	now, err := s.viewTime(ctx, a)
	if err != nil {
		return err
	}
	respond(w, http.StatusOK, chainInfo{
		ChainID:          s.manifest.ChainID,
		ConfirmedBlock:   strconv.FormatInt(a.number, 10),
		ConfirmedHash:    a.hash.Hex(),
		ConfirmedTime:    now,
		MockUSD:          s.chainAPI.profiles[binaryKind].TradeCollateral,
		OptimisticOracle: s.manifest.Uma.OptimisticOracle,
		Voting:           s.manifest.Uma.Voting,
	})
	return nil
}
