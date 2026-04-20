package handlers

import (
	"net/http"

	scheduledto "example.com/taskservice/internal/transport/http/handlers/dto/schedule"
	schedulemapper "example.com/taskservice/internal/transport/http/mapper"
	scheduleusecase "example.com/taskservice/internal/usecase/schedule"
)

type ScheduleHandler struct {
	usecase scheduleusecase.ScheduleUsecase
}

func NewScheduleHandler(usecase scheduleusecase.ScheduleUsecase) *ScheduleHandler {
	return &ScheduleHandler{usecase: usecase}
}

func (h *ScheduleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req scheduledto.CreateScheduleRequest

	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := schedulemapper.MapCreateScheduleRequestToInput(req)

	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.usecase.Create(
		r.Context(),
		input,
	)

	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, schedulemapper.MapScheduleToDTO(created))
}

func (h *ScheduleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)

	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	s, err := h.usecase.GetByID(r.Context(), id)

	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, schedulemapper.MapScheduleToDTO(s))
}

func (h *ScheduleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)

	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req scheduledto.UpdateScheduleRequest

	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := schedulemapper.MapUpdateScheduleRequestToInput(req)

	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	updated, err := h.usecase.Update(r.Context(), id, input)

	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, schedulemapper.MapScheduleToDTO(updated))
}

func (h *ScheduleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)

	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.Delete(r.Context(), id); err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ScheduleHandler) List(w http.ResponseWriter, r *http.Request) {
	schedules, err := h.usecase.List(r.Context())

	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	response := make([]scheduledto.ScheduleDTO, 0, len(schedules))

	for i := range schedules {
		response = append(response, schedulemapper.MapScheduleToDTO(&schedules[i]))
	}

	writeJSON(w, http.StatusOK, response)
}
