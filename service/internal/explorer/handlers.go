package explorer

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/go-chi/chi/v5"

	"github.com/prrr/internal/vrf"
	"github.com/prrr/pkg/types"
)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// GET /api/stats
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"totalEpochs":      s.store.CountEpochs(),
		"totalReports":     s.store.CountTotalReports(),
		"rmaxOutcomes":     s.store.CountTotalRmaxOutcomes(),
		"activeChallenges": s.store.CountActiveChallenges(),
	})
}

// GET /api/chain/status
func (s *Server) handleChainStatus(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	blockNum, err := s.chain.BlockNumber(r.Context())
	latencyMs := time.Since(start).Milliseconds()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "rpc unavailable")
		return
	}
	epochId, _ := s.chain.CurrentEpochId(r.Context())
	phase := uint8(0)
	if epochId > 0 {
		phase, _ = s.chain.CurrentPhase(r.Context(), epochId)
	}
	epochLength, _ := s.chain.EpochLength(r.Context())
	writeJSON(w, map[string]any{
		"blockNumber":    blockNum,
		"currentEpochId": epochId,
		"currentPhase":   types.Phase(phase).String(),
		"epochLength":    epochLength,
		"syncLatencyMs":  latencyMs,
	})
}

// GET /api/parameters
func (s *Server) handleParameters(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"RMIN":               formatEth(types.RMIN),
		"RMAX":               formatEth(types.RMAX),
		"DEPOSIT":            formatEth(types.DEPOSIT),
		"NMAX":               100,
		"RMAX_THRESHOLD":     "MAX_UINT256 / 100",
		"TPUB":               50,
		"RANDAO_LOOKAHEAD":   128,
		"CHALLENGE_DURATION": "7 days",
	})
}

// GET /api/epochs?limit=20&offset=0
func (s *Server) handleEpochs(w http.ResponseWriter, r *http.Request) {
	limit, offset := pagination(r)
	epochs, err := s.store.ListEpochs(limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]map[string]any, len(epochs))
	for i, e := range epochs {
		out[i] = epochJSON(e)
	}
	writeJSON(w, out)
}

// GET /api/epochs/:id
func (s *Server) handleEpoch(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid epoch id")
		return
	}
	epoch, err := s.store.GetEpoch(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "epoch not found")
		return
	}
	writeJSON(w, epochJSON(epoch))
}

// GET /api/epochs/:id/reports
func (s *Server) handleEpochReports(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid epoch id")
		return
	}
	reports, err := s.store.GetReportsByEpoch(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]map[string]any, len(reports))
	for i, rpt := range reports {
		out[i] = reportJSON(rpt)
	}
	writeJSON(w, out)
}

// GET /api/reports?limit=20&offset=0
func (s *Server) handleReports(w http.ResponseWriter, r *http.Request) {
	limit, offset := pagination(r)
	reports, err := s.store.ListReports(limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]map[string]any, len(reports))
	for i, rpt := range reports {
		out[i] = reportJSON(rpt)
	}
	writeJSON(w, out)
}

// GET /api/agents?limit=20&offset=0
func (s *Server) handleAgents(w http.ResponseWriter, r *http.Request) {
	limit, offset := pagination(r)
	agents, err := s.store.ListAgents(limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]map[string]any, len(agents))
	for i, a := range agents {
		out[i] = map[string]any{
			"address":     a.Address,
			"rmaxWins":    a.RmaxWins,
			"reports":     a.Reports,
			"hitRate":     a.HitRate,
			"totalEarned": formatEth(a.TotalEarned),
			"status":      a.Status,
		}
	}
	writeJSON(w, out)
}

// GET /api/agents/:address
func (s *Server) handleAgent(w http.ResponseWriter, r *http.Request) {
	address := chi.URLParam(r, "address")
	agent, err := s.store.GetAgent(address)
	if err != nil {
		writeError(w, http.StatusNotFound, "agent not found")
		return
	}
	recent, _ := s.store.GetReportsByAgent(address, 10, 0)
	writeJSON(w, map[string]any{
		"address":      agent.Address,
		"rmaxWins":     agent.RmaxWins,
		"reports":      agent.Reports,
		"hitRate":      agent.HitRate,
		"expectedRate": 1.0,
		"totalEarned":  formatEth(agent.TotalEarned),
		"status":       agent.Status,
		"recentEpochs": recent,
	})
}

// GET /api/validators
func (s *Server) handleValidators(w http.ResponseWriter, r *http.Request) {
	validators, err := s.store.ListValidators()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]map[string]any, len(validators))
	for i, v := range validators {
		out[i] = map[string]any{
			"address":      v.Address,
			"epochsServed": v.EpochsServed,
			"punishments":  v.Punishments,
			"status":       v.Status,
		}
	}
	writeJSON(w, out)
}

// GET /api/verify/vrf?validatorAddr=&Sk=&commitment=&sig=&epochId=
func (s *Server) handleVerifyVRF(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	skHex := q.Get("Sk")
	commitHex := q.Get("commitment")
	// sigHex := q.Get("sig")  — full sig verification requires Qk from chain
	validatorAddrStr := q.Get("validatorAddr")

	// Step 1: commitment check
	step1OK := false
	if skHex != "" && commitHex != "" {
		skBytes := hexDecode(skHex)
		commitment := hexDecode(commitHex)
		computed := crypto.Keccak256(skBytes)
		step1OK = bytes.Equal(computed, commitment)
	}
	_ = validatorAddrStr

	writeJSON(w, map[string]any{
		"valid": step1OK,
		"steps": []map[string]any{
			{"label": "commitment", "ok": step1OK,
				"detail": "keccak256(Sk) == stored commitment"},
			{"label": "ecrecover", "ok": false,
				"detail": "Qk required from chain — provide epochId for full check"},
		},
	})
}

// GET /api/verify/score?Sk=&reportHash=
func (s *Server) handleVerifyScore(w http.ResponseWriter, r *http.Request) {
	skHex := r.URL.Query().Get("Sk")
	hashHex := r.URL.Query().Get("reportHash")
	if skHex == "" || hashHex == "" {
		writeError(w, http.StatusBadRequest, "Sk and reportHash required")
		return
	}

	var Sk, hash [32]byte
	copy(Sk[:], hexDecode(skHex))
	copy(hash[:], hexDecode(hashHex))

	score := vrf.Score(Sk, hash)
	isRmax := score.Cmp(types.RMAX) == 0
	scoreLabel := "RMIN"
	detail := "h > RMAX_THRESHOLD → RMIN (expected for ~99% of reports)"
	if isRmax {
		scoreLabel = "RMAX"
		detail = "h ≤ RMAX_THRESHOLD → RMAX (lottery win, p=1%)"
	}

	writeJSON(w, map[string]any{
		"score":    scoreLabel,
		"scoreWei": score.String(),
		"detail":   detail,
	})
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func pagination(r *http.Request) (limit, offset int) {
	limit = 20
	offset = 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	return
}

func formatEth(wei *big.Int) string {
	if wei == nil {
		return "0.0000"
	}
	f := new(big.Float).SetInt(wei)
	eth := new(big.Float).Quo(f, new(big.Float).SetFloat64(1e18))
	return fmt.Sprintf("%.4f", eth)
}

func epochJSON(e *types.Epoch) map[string]any {
	return map[string]any{
		"id":              e.ID,
		"phase":           e.Phase.String(),
		"reportCount":     e.ReportCount,
		"futureBlock":     e.FutureBlock,
		"rank1Agent":      e.Rank1Agent,
		"rank2Agent":      e.Rank2Agent,
		"rank1Score":      scoreLabel(e.Rank1Score),
		"rank2Score":      scoreLabel(e.Rank2Score),
		"rank1Reward":     formatEth(e.Rank1Reward),
		"validatorReward": formatEth(e.ValidatorReward),
		"algoCase":        e.AlgoCase,
		"fraudProven":     e.FraudProven,
	}
}

func reportJSON(r *types.Report) map[string]any {
	return map[string]any{
		"epochId":    r.EpochID,
		"agent":      r.Agent,
		"reportHash": r.ReportHash,
		"score":      scoreLabel(r.Score),
		"rank":       r.Rank,
		"block":      r.Block,
		"reward":     formatEth(r.Reward),
		"status":     r.Status,
	}
}

func scoreLabel(s *big.Int) string {
	if s == nil || s.Sign() == 0 {
		return ""
	}
	if s.Cmp(types.RMAX) == 0 {
		return "RMAX"
	}
	if s.Cmp(types.RMIN) == 0 {
		return "RMIN"
	}
	return s.String()
}

func hexDecode(s string) []byte {
	if len(s) >= 2 && s[:2] == "0x" {
		s = s[2:]
	}
	b, _ := hex.DecodeString(s)
	return b
}
