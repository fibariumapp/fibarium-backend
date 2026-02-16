package transport

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"web/internal/config"
	"web/internal/domain"
	"web/internal/provider/postgres"

	"fibarium/go-kit/log"

	"github.com/gorilla/mux"
	jsoniter "github.com/json-iterator/go"
	"github.com/puzpuzpuz/xsync/v3"
	"go.uber.org/zap"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

type Handler struct {
	repo       *postgres.Repo
	logger     *log.Logger
	cfg        *config.Config
	frens      *xsync.MapOf[uint64, []byte]
	frensCover []byte
}

func NewHandler(cfg *config.Config, repo *postgres.Repo, logger *log.Logger) *Handler {
	return &Handler{
		repo:       repo,
		cfg:        cfg,
		logger:     logger,
		frens:      xsync.NewMapOf[uint64, []byte](),
		frensCover: getFrensCoverMetadata(cfg.Static.BaseURL),
	}
}

func (h *Handler) Start(ctx context.Context) error {
	items, err := h.repo.GetFrensList(ctx)
	if err != nil {
		return nil
	}

	for i := range items {
		items[i].Image = getFrensImageURL(h.cfg.Static.BaseURL, items[i].Image)
		resp, err := json.Marshal(items[i])
		if err != nil {
			return err
		}

		h.frens.Store(items[i].Index, resp)
	}

	return nil
}

func (h *Handler) GetFrensMetadata(writer http.ResponseWriter, request *http.Request) {
	value := mux.Vars(request)["index"]
	if value == "cover" {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write(h.frensCover)

		return
	}

	index, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		h.responseError(writer, http.StatusBadRequest, fmt.Sprintf("invalid index: %s", value))
		return
	}

	if index > 10000 {
		h.responseError(writer, http.StatusBadRequest, "maximum index is 10000")
		return
	}

	if resp, ok := h.frens.Load(index); ok {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write(resp)

		return
	}

	item, err := h.repo.GetFrensNFT(request.Context(), index)
	if err != nil {
		if errors.Is(err, domain.ErrEntityNotFound) {
			h.responseError(writer, http.StatusNotFound, fmt.Sprintf("frens with index: %d not found", index))
			return
		}

		h.logger.Info("internal server error", zap.Error(err), zap.Uint64("index", index))
		h.responseError(writer, http.StatusInternalServerError, "internal server error")
		return
	}

	item.Image = getFrensImageURL(h.cfg.Static.BaseURL, item.Image)
	resp, err := json.Marshal(item)
	if err != nil {
		h.responseError(writer, http.StatusInternalServerError, "internal server error")
		return
	}

	h.frens.Store(index, resp)
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	_, _ = writer.Write(resp)
}

type Error struct {
	Message string `json:"message"`
}

func (h *Handler) responseError(writer http.ResponseWriter, statusCode int, text string) {
	writer.WriteHeader(statusCode)
	err := json.NewEncoder(writer).Encode(&Error{Message: text})
	if err != nil {
		h.logger.Info("responseError: error", zap.Error(err), zap.Int("statusCode", statusCode))
	}

	h.logger.Info("responseError: error text", zap.String("text", text), zap.Int("statusCode", statusCode))
}

func getFrensImageURL(baseURL, image string) string {
	return fmt.Sprintf("%s/frens/%s", baseURL, image)
}

func getFrensCoverMetadata(baseURL string) []byte {
	data := domain.NftCoverMetadata{
		Name:        "Fibarium Frens",
		Description: "Enter the realm of Fibarium Frens – an exclusive NFT collection where innovation roars. Claim your piece of this legendary ecosystem: 10,000 uniquely crafted Lions await, each with distinctive rarity tiers (Common, Famous, Legendary). These digital trophies reward Fibarium's most devoted users and community champions. Holders unlock elite privileges: access to private guilds, enhanced withdrawal limits, and turbocharged earning potential. The pride awaits – will you lead the hunt?",
		Image:       fmt.Sprintf("%s/frens/cover.jpg", baseURL),
		CoverImage:  fmt.Sprintf("%s/frens/background.jpg", baseURL),
		SocialLinks: []string{"https://fibarium.com"},
	}

	resp, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}

	return resp
}
