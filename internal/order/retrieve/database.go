package retrieve

import (
	"time"

	"github.com/google/uuid"
)
type size struct{
	Small string `json:"small:omitempty"`
	Medium string `json:"medium:omitempty"`
	Big string `json:"big:omitempty"` 
}
type OrderItem struct{
	Product string
	Size size
	Quantity int
}

type status struct{
	Created string `json:"created,omitempty"`
	Progress string `json:"progress,omitempty"`
	Cancelled string `json:"cancelled,omitempty"`
	Dispatched string `json:"dispatched,omitempty"`
	Delivered string `json:"delivered,omitempty"`
}

type GetOrder struct{
	Id uuid.UUID
	Created time.Time
	Status status
	Order OrderItem
}

func RetrieveOrder()GetOrder{
	
}