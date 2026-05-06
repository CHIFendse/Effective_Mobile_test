package models

import (
    "encoding/json"
    "time"

    "github.com/google/uuid"
)

const layout = "01-2006"

type CustomDate struct {
    Time time.Time
}

func (cd *CustomDate) UnmarshalJSON(b []byte) error {
    var s string
    if err := json.Unmarshal(b, &s); err != nil {
        return err
    }
    t, err := time.Parse(layout, s)
    if err != nil {
        return err
    }
    cd.Time = t
    return nil
}

func (cd CustomDate) MarshalJSON() ([]byte, error) {
    return json.Marshal(cd.Time.Format(layout))
}

type Subscription struct {
    ID          uuid.UUID   `json:"id"`
    ServiceName string      `json:"service_name"`
    Price       int         `json:"price"`
    UserID      uuid.UUID   `json:"user_id"`
    StartDate   CustomDate  `json:"start_date"`
    EndDate     *CustomDate `json:"end_date,omitempty"`
}