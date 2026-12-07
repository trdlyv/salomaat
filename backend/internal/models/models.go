package models

// User represents a platform user or admin.
type User struct {
	ID          int64       `json:"id"`
	Login       string      `json:"login"`
	FullName    string      `json:"full_name"`
	Phone       string      `json:"phone,omitempty"`
	Role        string      `json:"role"`
	IsBlocked   bool        `json:"is_blocked"`
	BlockReason string      `json:"block_reason,omitempty"`
	RatingAvg   float64     `json:"rating_avg"`
	RatingCount int         `json:"rating_count"`
	ExtraData   string      `json:"extra_data,omitempty"`
	Privileges  []Privilege `json:"privileges,omitempty"`
	CreatedAt   string      `json:"created_at,omitempty"`
	UpdatedAt   string      `json:"updated_at,omitempty"`
}

// Privilege represents an extra privilege granted by an admin.
type Privilege struct {
	ID           int64   `json:"id"`
	UserID       int64   `json:"user_id"`
	PrivilegeKey string  `json:"privilege_key"`
	GrantedBy    *int64  `json:"granted_by,omitempty"`
	Note         string  `json:"note"`
	ExpiresAt    *string `json:"expires_at,omitempty"`
	CreatedAt    string  `json:"created_at"`
}

// Region represents a city district or tourist area defined by an admin.
type Region struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	Slug           string  `json:"slug"`
	Description    string  `json:"description"`
	CenterLat      float64 `json:"center_lat"`
	CenterLng      float64 `json:"center_lng"`
	RadiusKm       float64 `json:"radius_km"`
	PolygonGeoJSON string  `json:"polygon_geojson"`
	IsActive       bool    `json:"is_active"`
	CreatedBy      *int64  `json:"created_by,omitempty"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

// Feature represents a dynamic amenity/attribute added by an admin.
type Feature struct {
	ID        int64  `json:"id"`
	Key       string `json:"key"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	Category  string `json:"category"`
	ValueType string `json:"value_type"`
	IsActive  bool   `json:"is_active"`
	Value     string `json:"value,omitempty"`
}

// PropertyMedia represents an uploaded image or video for a property.
type PropertyMedia struct {
	ID           int64  `json:"id"`
	PropertyID   int64  `json:"property_id"`
	MediaType    string `json:"media_type"`
	FilePath     string `json:"file_path"`
	URL          string `json:"url"`
	OriginalName string `json:"original_name"`
	MimeType     string `json:"mime_type"`
	FileSize     int64  `json:"file_size"`
	SortOrder    int    `json:"sort_order"`
	IsCover      bool   `json:"is_cover"`
	CreatedAt    string `json:"created_at"`
}

// PropertyOwnerSummary is a compact public representation of the landlord/owner.
type PropertyOwnerSummary struct {
	ID          int64   `json:"id"`
	Login       string  `json:"login"`
	FullName    string  `json:"full_name"`
	RatingAvg   float64 `json:"rating_avg"`
	RatingCount int     `json:"rating_count"`
	Verified    bool    `json:"verified"`
}

// Property represents a rental apartment or hotel.
type Property struct {
	ID            int64                 `json:"id"`
	RegionID      *int64                `json:"region_id"`
	RegionName    string                `json:"region_name,omitempty"`
	OwnerID       *int64                `json:"owner_id"`
	CreatedBy     int64                 `json:"created_by"`
	Type          string                `json:"type"`
	Title         string                `json:"title"`
	Description   string                `json:"description"`
	Address       string                `json:"address"`
	Latitude      float64               `json:"latitude"`
	Longitude     float64               `json:"longitude"`
	DistanceKm    *float64              `json:"distance_km,omitempty"`
	PriceAmount   float64               `json:"price_amount"`
	PriceCurrency string                `json:"price_currency"`
	PricePeriod   string                `json:"price_period"`
	RoomsCount    int                   `json:"rooms_count"`
	MaxGuests     int                   `json:"max_guests"`
	ContactPhone  string                `json:"contact_phone"`
	IsAvailable   bool                  `json:"is_available"`
	IsPublished   bool                  `json:"is_published"`
	RatingAvg     float64               `json:"rating_avg"`
	RatingCount   int                   `json:"rating_count"`
	ExtraData     string                `json:"extra_data"`
	CoverImage    string                `json:"cover_image,omitempty"`
	Owner         *PropertyOwnerSummary `json:"owner,omitempty"`
	Media         []PropertyMedia       `json:"media,omitempty"`
	Features      []Feature             `json:"features,omitempty"`
	CreatedAt     string                `json:"created_at"`
	UpdatedAt     string                `json:"updated_at"`
}

// MapMarker is a lightweight payload for map rendering.
type MapMarker struct {
	ID            int64   `json:"id"`
	Type          string  `json:"type"`
	Title         string  `json:"title"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	PriceAmount   float64 `json:"price_amount"`
	PriceCurrency string  `json:"price_currency"`
	PricePeriod   string  `json:"price_period"`
	RatingAvg     float64 `json:"rating_avg"`
	CoverImage    string  `json:"cover_image,omitempty"`
}

// Rating represents a 0.1-5.0 score submitted by a user.
type Rating struct {
	ID           int64   `json:"id"`
	RaterID      int64   `json:"rater_id"`
	RaterLogin   string  `json:"rater_login,omitempty"`
	TargetType   string  `json:"target_type"`
	TargetUserID *int64  `json:"target_user_id,omitempty"`
	PropertyID   *int64  `json:"property_id,omitempty"`
	Score        float64 `json:"score"`
	Comment      string  `json:"comment"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
}

// SupportMessage represents a user-to-admin contact ticket or inquiry.
type SupportMessage struct {
	ID            int64   `json:"id"`
	UserID        *int64  `json:"user_id,omitempty"`
	UserLogin     string  `json:"user_login,omitempty"`
	SenderName    string  `json:"sender_name"`
	SenderContact string  `json:"sender_contact"`
	Category      string  `json:"category"`
	Subject       string  `json:"subject"`
	Message       string  `json:"message"`
	Status        string  `json:"status"`
	AdminReply    string  `json:"admin_reply"`
	RepliedBy     *int64  `json:"replied_by,omitempty"`
	RepliedAt     *string `json:"replied_at,omitempty"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

// AdminContactInfo exposes public admin contact channels for users.
type AdminContactInfo struct {
	AdminName  string `json:"admin_name"`
	AdminLogin string `json:"admin_login"`
	Phone      string `json:"phone"`
	Telegram   string `json:"telegram"`
	Email      string `json:"email"`
	WorkHours  string `json:"work_hours"`
}

// TaxiRide represents a cyber taxi booking linked to a route or property.
type TaxiRide struct {
	ID             int64   `json:"id"`
	UserID         *int64  `json:"user_id,omitempty"`
	UserLogin      string  `json:"user_login,omitempty"`
	PassengerName  string  `json:"passenger_name"`
	PassengerPhone string  `json:"passenger_phone"`
	PickupAddress  string  `json:"pickup_address"`
	PickupLat      float64 `json:"pickup_lat"`
	PickupLng      float64 `json:"pickup_lng"`
	DropoffAddress string  `json:"dropoff_address"`
	DropoffLat     float64 `json:"dropoff_lat"`
	DropoffLng     float64 `json:"dropoff_lng"`
	PropertyID     *int64  `json:"property_id,omitempty"`
	Tariff         string  `json:"tariff"`
	DistanceKm     float64 `json:"distance_km"`
	EstimatedPrice float64 `json:"estimated_price"`
	DriverName     string  `json:"driver_name"`
	CarModel       string  `json:"car_model"`
	CarPlate       string  `json:"car_plate"`
	EtaMinutes     int     `json:"eta_minutes"`
	Status         string  `json:"status"`
	Notes          string  `json:"notes"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

// AISuggestionLink is an actionable recommendation returned by the AI assistant.
type AISuggestionLink struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Route    string `json:"route"`
	Badge    string `json:"badge"`
}

// AIAskResponse represents a response from the CyberStay AI assistant.
type AIAskResponse struct {
	Answer      string             `json:"answer"`
	Intent      string             `json:"intent"`
	Suggestions []AISuggestionLink `json:"suggestions,omitempty"`
}
