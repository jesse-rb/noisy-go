package noisy

import (
	"net/http"
	"strconv"

	"github.com/jesse-rb/noisy-go/services/util"
)

type randomStringResponse struct {
	Data string `json:"data"`
}

func NewServeMux(h *HTTPHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/random_string", h.RandomStringHandler)
	mux.HandleFunc("/random_image", h.RandomImageHandler)
	mux.HandleFunc("/random_image_gray_scale", h.RandomImageGrayScaleHandler)

	return mux
}

type HTTPHandler struct {
	Service *Service
}

func NewHTTPHandler(service *Service) *HTTPHandler {
	return &HTTPHandler{
		Service: service,
	}
}

func (h *HTTPHandler) RandomStringHandler(w http.ResponseWriter, r *http.Request) {
	// Parse query
	length := 5
	var alphabet *string
	var err error

	queryLength := r.URL.Query().Get("length")
	if queryLength != "" {
		length, err = strconv.Atoi(queryLength)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
		}
	}

	queryAlphabet := r.URL.Query().Get("alphabet")
	if queryAlphabet != "" {
		alphabet = &queryAlphabet
	}

	data, err := h.Service.RandomString(length, alphabet)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	response := randomStringResponse{
		Data: data,
	}

	err = util.WriteJSON(w, response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func (h *HTTPHandler) RandomImageHandler(w http.ResponseWriter, r *http.Request) {
	data, err := h.Service.RandomImageData(8, 8)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	response, err := util.RGBAToPNGBytes(data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	err = util.WritePNG(w, response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func (h *HTTPHandler) RandomImageGrayScaleHandler(w http.ResponseWriter, r *http.Request) {
	data, err := h.Service.RandomImageDataGrayScale(8, 8)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	response, err := util.RGBAToPNGBytes(data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	err = util.WritePNG(w, response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}
