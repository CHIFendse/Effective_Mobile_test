package postgres

import (
    "database/sql"
    "effective_mobile_test/internal/models"
    "time"

    "github.com/google/uuid"
)

type SubscriptionRepo struct {
    db *sql.DB
}

func NewSubscriptionRepo(db *sql.DB) *SubscriptionRepo {
    return &SubscriptionRepo{db: db}
}

func (r *SubscriptionRepo) Create(sub *models.Subscription) error {
    query := `INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date) 
              VALUES ($1, $2, $3, $4, $5, $6)`
    
    var endDate interface{}
    if sub.EndDate != nil {
        endDate = sub.EndDate.Time
    }

    _, err := r.db.Exec(query, sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate.Time, endDate)
    return err
}

func (r *SubscriptionRepo) GetTotal(userID uuid.UUID, serviceName string, from, to time.Time) (int, error) {
    var total int
    query := `
        SELECT COALESCE(SUM(price), 0) 
        FROM subscriptions 
        WHERE user_id = $1 
          AND service_name = $2 
          AND start_date >= $3 
          AND start_date <= $4`
    
    err := r.db.QueryRow(query, userID, serviceName, from, to).Scan(&total)
    return total, err
}

func (r *SubscriptionRepo) GetByID(id uuid.UUID) (*models.Subscription, error) {
    var s models.Subscription
    var tStart time.Time
    var tEnd sql.NullTime

    query := `SELECT id, service_name, price, user_id, start_date, end_date 
              FROM subscriptions WHERE id = $1`
              
    err := r.db.QueryRow(query, id).Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &tStart, &tEnd)
    if err != nil {
        return nil, err
    }
    
    s.StartDate = models.CustomDate{Time: tStart}
    if tEnd.Valid {
        s.EndDate = &models.CustomDate{Time: tEnd.Time}
    }
    
    return &s, nil
}

func (r *SubscriptionRepo) List() ([]models.Subscription, error) {
    query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`
    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var subs []models.Subscription
    for rows.Next() {
        var s models.Subscription
        var tStart time.Time
        var tEnd sql.NullTime

        if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &tStart, &tEnd); err != nil {
            return nil, err
        }
        
        s.StartDate = models.CustomDate{Time: tStart}
        if tEnd.Valid {
            s.EndDate = &models.CustomDate{Time: tEnd.Time}
        }
        
        subs = append(subs, s)
    }
    
    return subs, rows.Err()
}

func (r *SubscriptionRepo) Update(s *models.Subscription) error {
    var endDate interface{}
    if s.EndDate != nil {
        endDate = s.EndDate.Time
    }

    query := `UPDATE subscriptions 
              SET service_name=$1, price=$2, start_date=$3, end_date=$4 
              WHERE id=$5`
              
    _, err := r.db.Exec(query, s.ServiceName, s.Price, s.StartDate.Time, endDate, s.ID)
    return err
}

func (r *SubscriptionRepo) Delete(id uuid.UUID) error {
    _, err := r.db.Exec("DELETE FROM subscriptions WHERE id = $1", id)
    return err
}