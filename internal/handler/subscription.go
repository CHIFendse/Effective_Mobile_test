package handler

import (
    "encoding/json"
    "log"
    "net/http"

    "effective_mobile_test/internal/models"
    "effective_mobile_test/internal/service"
    "github.com/google/uuid"
)

type SubscriptionHandler struct {
    service *service.SubscriptionService
}

func NewSubscriptionHandler(s *service.SubscriptionService) *SubscriptionHandler {
    return &SubscriptionHandler{service: s}
}

func (h *SubscriptionHandler) HandleSubscription(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodPost:
        h.Create(w, r)
    case http.MethodGet:
        if r.URL.Query().Get("id") != "" {
            h.GetByID(w, r)
        } else {
            h.List(w, r)
        }
    case http.MethodPut:
        h.Update(w, r)
    case http.MethodDelete:
        h.Delete(w, r)
    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
}

func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
    log.Println("[INFO] POST /subscriptions - Create request")
    var sub models.Subscription
    if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
        log.Printf("[ERROR] Failed to decode body: %v", err)
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }

    if err := h.service.Create(&sub); err != nil {
        log.Printf("[ERROR] Service failed: %v", err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(sub)
}

func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    idStr := r.URL.Query().Get("id")
    log.Printf("[INFO] GET /subscriptions?id=%s", idStr)
    id, err := uuid.Parse(idStr)
    if err != nil {
        http.Error(w, "Invalid UUID", http.StatusBadRequest)
        return
    }

    sub, err := h.service.GetByID(id)
    if err != nil {
        log.Printf("[WARN] Subscription %s not found", id)
        http.Error(w, "Not found", http.StatusNotFound)
        return
    }

    json.NewEncoder(w).Encode(sub)
}

func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
    log.Println("[INFO] GET /subscriptions - List request")
    subs, err := h.service.List()
    if err != nil {
        log.Printf("[ERROR] List failed: %v", err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(subs)
}

func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
    log.Println("[INFO] PUT /subscriptions - Update request")
    var sub models.Subscription
    if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
        log.Printf("[ERROR] Update decode error: %v", err)
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }

    if err := h.service.Update(&sub); err != nil {
        log.Printf("[ERROR] Update failed: %v", err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(sub)
}

func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
    idStr := r.URL.Query().Get("id")
    log.Printf("[INFO] DELETE /subscriptions?id=%s", idStr)
    id, err := uuid.Parse(idStr)
    if err != nil {
        http.Error(w, "Invalid UUID", http.StatusBadRequest)
        return
    }

    if err := h.service.Delete(id); err != nil {
        log.Printf("[ERROR] Delete failed: %v", err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}

func (h *SubscriptionHandler) GetTotal(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()
    log.Printf("[INFO] GET /subscriptions/total - UserID: %s", q.Get("user_id"))
    
    userID, err := uuid.Parse(q.Get("user_id"))
    if err != nil {
        http.Error(w, "Invalid user_id", http.StatusBadRequest)
        return
    }
    
    serviceName := q.Get("service_name")
    from := q.Get("from")
    to := q.Get("to")

    total, err := h.service.CalculateTotal(userID, serviceName, from, to)
    if err != nil {
        log.Printf("[ERROR] Calculation error: %v", err)
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    json.NewEncoder(w).Encode(map[string]int{"total_cost": total})
}