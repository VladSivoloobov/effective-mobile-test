package subscription

import (
	"time"

	"github.com/google/uuid"
)

// Subscription represents a subscription record.
// DateStart/DateEnd store first day of month/year for period filtering.
type Subscription struct {
	ID        uuid.UUID `pg:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	Name      string    `pg:"name" json:"service_name"`
	UserID    uuid.UUID `pg:"user_id,type:uuid" json:"user_id"`
	DateStart time.Time `pg:"date_start" json:"date_start"`
	DateEnd   time.Time `pg:"date_end" json:"date_end"`
	Price     int       `pg:"price" json:"price"`
}
