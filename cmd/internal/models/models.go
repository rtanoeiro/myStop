// Package models holds the response types of the PTV Timetable API v3.
//
// The types mirror the definitions in the API's Swagger spec
// (https://timetableapi.ptv.vic.gov.au/swagger/docs/v3), limited to the ones
// that appear in endpoint responses. Field comments are the spec's own
// descriptions. RoutesResponse is the one type not from the spec: it follows
// a real response, because the spec is wrong about GET /v3/routes.
//
// Timestamps are *time.Time and nested objects are pointers, so a value the
// API omits or sends as null decodes to nil.
package models

import "time"

// ---- Responses: the top-level object each endpoint returns ----

// DeparturesResponse mirrors the spec's V3.DeparturesResponse definition.
//
// Returned by:
//
//	GET /v3/departures/route_type/{route_type}/stop/{stop_id}
//	GET /v3/departures/route_type/{route_type}/stop/{stop_id}/route/{route_id}
type DeparturesResponse struct {
	// Timetabled and real-time service departures
	Departures []Departure `json:"departures"`

	// A train station, tram stop, bus stop, regional coach stop or Night Bus stop
	Stops map[string]StopModel `json:"stops"`

	// Train lines, tram routes, bus routes, regional coach routes, Night Bus
	// routes
	Routes map[string]map[string]any `json:"routes"`

	// Individual trips/services of a route
	Runs map[string]Run `json:"runs"`

	// Directions of travel of route
	Directions map[string]Direction `json:"directions"`

	// Disruption information applicable to relevant routes or stops
	Disruptions map[string]Disruption `json:"disruptions"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// DirectionsResponse mirrors the spec's V3.DirectionsResponse definition.
//
// Returned by:
//
//	GET /v3/directions/route/{route_id}
//	GET /v3/directions/{direction_id}
//	GET /v3/directions/{direction_id}/route_type/{route_type}
type DirectionsResponse struct {
	// Directions of travel of route
	Directions []DirectionWithDescription `json:"directions"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// DisruptionModesResponse mirrors the spec's V3.DisruptionModesResponse
// definition.
//
// Returned by:
//
//	GET /v3/disruptions/modes
type DisruptionModesResponse struct {
	// Transport mode identifiers
	DisruptionModes []DisruptionMode `json:"disruption_modes"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// DisruptionResponse mirrors the spec's V3.DisruptionResponse definition.
//
// Returned by:
//
//	GET /v3/disruptions/{disruption_id}
type DisruptionResponse struct {
	// Disruption information applicable to relevant routes or stops
	Disruption *Disruption `json:"disruption"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// DisruptionsResponse mirrors the spec's V3.DisruptionsResponse definition.
//
// Returned by:
//
//	GET /v3/disruptions
//	GET /v3/disruptions/route/{route_id}
//	GET /v3/disruptions/route/{route_id}/stop/{stop_id}
//	GET /v3/disruptions/stop/{stop_id}
type DisruptionsResponse struct {
	// Disruption information applicable to relevant routes or stops
	Disruptions *Disruptions `json:"disruptions"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// ErrorResponse mirrors the spec's V3.ErrorResponse definition: an error
// response.
type ErrorResponse struct {
	// Error message
	Message string `json:"message"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// FareEstimateResponse mirrors the spec's V3.FareEstimateResponse definition.
//
// Returned by:
//
//	GET /v3/fare_estimate/min_zone/{minZone}/max_zone/{maxZone}
type FareEstimateResponse struct {
	FareEstimateResultStatus *FareEstimateResultStatus `json:"FareEstimateResultStatus"`
	FareEstimateResult       *FareEstimateResult       `json:"FareEstimateResult"`
}

// OutletGeolocationResponse mirrors the spec's V3.OutletGeolocationResponse
// definition.
//
// Returned by:
//
//	GET /v3/outlets/location/{latitude},{longitude}
type OutletGeolocationResponse struct {
	// myki ticket outlets
	Outlets []OutletGeolocation `json:"outlets"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// OutletResponse mirrors the spec's V3.OutletResponse definition.
//
// Returned by:
//
//	GET /v3/outlets
type OutletResponse struct {
	// myki ticket outlets
	Outlets []Outlet `json:"outlets"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// RouteResponse mirrors the spec's V3.RouteResponse definition.
//
// Returned by:
//
//	GET /v3/routes/{route_id}
//
// The spec lists GET /v3/routes here too, but the live API answers that
// endpoint with a list: see RoutesResponse.
type RouteResponse struct {
	// Train lines, tram routes, bus routes, regional coach routes, Night Bus
	// routes
	Route *RouteWithStatus `json:"route"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// RoutesResponse is what GET /v3/routes really returns. It is not in the spec,
// which declares RouteResponse (a single "route") for that endpoint; the live
// API sends a "routes" array instead.
//
// Returned by:
//
//	GET /v3/routes
type RoutesResponse struct {
	// Train lines, tram routes, bus routes, regional coach routes, Night Bus
	// routes
	Routes []RouteWithStatus `json:"routes"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// RouteTypesResponse mirrors the spec's V3.RouteTypesResponse definition.
//
// Returned by:
//
//	GET /v3/route_types
type RouteTypesResponse struct {
	// Transport mode identifiers
	RouteTypes []RouteType `json:"route_types"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// RunResponse mirrors the spec's V3.RunResponse definition.
//
// Returned by:
//
//	GET /v3/runs/{run_ref}/route_type/{route_type}
type RunResponse struct {
	// Individual trip/service of a route
	Run *Run `json:"run"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// RunsResponse mirrors the spec's V3.RunsResponse definition.
//
// Returned by:
//
//	GET /v3/runs/route/{route_id}
//	GET /v3/runs/route/{route_id}/route_type/{route_type}
//	GET /v3/runs/{run_ref}
type RunsResponse struct {
	// Individual trips/services of a route
	Runs []Run `json:"runs"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// SearchResult mirrors the spec's V3.SearchResult definition.
//
// Returned by:
//
//	GET /v3/search/{search_term}
type SearchResult struct {
	// Train stations, tram stops, bus stops, regional coach stops or Night Bus
	// stops
	Stops []ResultStop `json:"stops"`

	// Train lines, tram routes, bus routes, regional coach routes, Night Bus
	// routes
	Routes []ResultRoute `json:"routes"`

	// myki ticket outlets
	Outlets []ResultOutlet `json:"outlets"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// StopResponse mirrors the spec's V3.StopResponse definition.
//
// Returned by:
//
//	GET /v3/stops/{stop_id}/route_type/{route_type}
type StopResponse struct {
	// A metropolitan or V/Line train station
	Stop *StopDetails `json:"stop"`

	// Disruption information applicable to relevant routes or stops
	Disruptions map[string]Disruption `json:"disruptions"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// StoppingPattern mirrors the spec's V3.StoppingPattern definition.
//
// Returned by:
//
//	GET /v3/pattern/run/{run_ref}/route_type/{route_type}
type StoppingPattern struct {
	// Disruption information applicable to relevant routes or stops
	Disruptions []Disruption `json:"disruptions"`

	// Timetabled and real-time service departures
	Departures []PatternDeparture `json:"departures"`

	// A train station, tram stop, bus stop, regional coach stop or Night Bus stop
	Stops map[string]StoppingPatternStop `json:"stops"`

	// Train lines, tram routes, bus routes, regional coach routes, Night Bus
	// routes
	Routes map[string]map[string]any `json:"routes"`

	// Individual trips/services of a route
	Runs map[string]Run `json:"runs"`

	// Directions of travel of route
	Directions map[string]Direction `json:"directions"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// StopsByDistanceResponse mirrors the spec's V3.StopsByDistanceResponse
// definition.
//
// Returned by:
//
//	GET /v3/stops/location/{latitude},{longitude}
type StopsByDistanceResponse struct {
	// Train stations, tram stops, bus stops, regional coach stops or Night Bus
	// stops
	Stops []StopGeosearch `json:"stops"`

	// Disruption information applicable to relevant routes or stops
	Disruptions map[string]Disruption `json:"disruptions"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// StopsOnRouteResponse mirrors the spec's V3.StopsOnRouteResponse definition.
//
// Returned by:
//
//	GET /v3/stops/route/{route_id}/route_type/{route_type}
type StopsOnRouteResponse struct {
	// Train stations, tram stops, bus stops, regional coach stops or Night Bus
	// stops
	Stops []StopOnRoute `json:"stops"`

	// Disruption information applicable to relevant routes or stops
	Disruptions map[string]Disruption `json:"disruptions"`

	// GeoPath for the route
	Geopath []map[string]any `json:"geopath"`

	// EFA URL used to fetch stops (for debugging)
	RequestURL []string `json:"RequestUrl"`

	// API Status / Metadata
	Status *Status `json:"status"`
}

// ---- Shared types used inside the responses ----

// Departure mirrors the spec's V3.Departure definition.
type Departure struct {
	// Stop identifier
	StopID int `json:"stop_id"`

	// Route identifier
	RouteID int `json:"route_id"`

	// Numeric trip/service run identifier. Defaults to -1 when run identifier is
	// Alphanumeric
	RunID int `json:"run_id"`

	// Alphanumeric trip/service run identifier
	RunRef string `json:"run_ref"`

	// Direction of travel identifier
	DirectionID int `json:"direction_id"`

	// Disruption information identifier(s)
	DisruptionIDs []int64 `json:"disruption_ids"`

	// Scheduled (i.e. timetabled) departure time and date in ISO 8601 UTC format
	ScheduledDepartureUTC *time.Time `json:"scheduled_departure_utc"`

	// Real-time estimate of departure time and date in ISO 8601 UTC format
	EstimatedDepartureUTC *time.Time `json:"estimated_departure_utc"`

	// Indicates if the metropolitan train service is at the platform at the time
	// of query; returns false for other modes
	AtPlatform bool `json:"at_platform"`

	// Platform number at stop (metropolitan train only; returns null for other
	// modes)
	PlatformNumber string `json:"platform_number"`

	// Flag indicating special condition for run (e.g. RR Reservations Required, GC
	// Guaranteed Connection, DOO Drop Off Only, PUO Pick Up Only, MO Mondays only,
	// TU Tuesdays only, WE Wednesdays only, TH Thursdays only, FR Fridays only, SS
	// School days only; ignore E flag)
	Flags string `json:"flags"`

	// Chronological sequence for the departures in a run. Order ascendingly by
	// this field to get chronological order (earliest first) of departures with
	// the same run_ref. NOTE, this field is not always N+1 or N-1 of the previous
	// or following departure. e.g 100, 200, 250, 300 instead of 1, 2, 3, 4
	DepartureSequence int `json:"departure_sequence"`

	// Additional descriptive text associated with the departure
	DepartureNote string `json:"departure_note"`
}

// Direction mirrors the spec's V3.Direction definition.
type Direction struct {
	// Direction of travel identifier
	DirectionID int `json:"direction_id"`

	// Name of direction of travel
	DirectionName string `json:"direction_name"`

	// Route identifier
	RouteID int `json:"route_id"`

	// Transport mode identifier
	RouteType int `json:"route_type"`
}

// DirectionWithDescription mirrors the spec's V3.DirectionWithDescription
// definition.
type DirectionWithDescription struct {
	RouteDirectionDescription string `json:"route_direction_description"`

	// Direction of travel identifier
	DirectionID int `json:"direction_id"`

	// Name of direction of travel
	DirectionName string `json:"direction_name"`

	// Route identifier
	RouteID int `json:"route_id"`

	// Transport mode identifier
	RouteType int `json:"route_type"`
}

// Disruption mirrors the spec's V3.Disruption definition.
type Disruption struct {
	// Disruption information identifier
	DisruptionID int64 `json:"disruption_id"`

	// Headline title summarising disruption information
	Title string `json:"title"`

	// URL of relevant article on PTV website
	URL string `json:"url"`

	// Description of the disruption
	Description string `json:"description"`

	// Status of the disruption (e.g. "Planned", "Current")
	DisruptionStatus string `json:"disruption_status"`

	// Type of disruption
	DisruptionType string `json:"disruption_type"`

	// Date and time disruption information is published on PTV website, in ISO
	// 8601 UTC format
	PublishedOn *time.Time `json:"published_on"`

	// Date and time disruption information was last updated by PTV, in ISO 8601
	// UTC format
	LastUpdated *time.Time `json:"last_updated"`

	// Date and time at which disruption begins, in ISO 8601 UTC format
	FromDate *time.Time `json:"from_date"`

	// Date and time at which disruption ends, in ISO 8601 UTC format (returns null
	// if unknown)
	ToDate *time.Time `json:"to_date"`

	// Route relevant to a disruption (if applicable)
	Routes []DisruptionRoute `json:"routes"`

	// Stop relevant to a disruption (if applicable)
	Stops []DisruptionStop `json:"stops"`

	Colour         string `json:"colour"`
	DisplayOnBoard bool   `json:"display_on_board"`
	DisplayStatus  bool   `json:"display_status"`
}

// DisruptionDirection mirrors the spec's V3.DisruptionDirection definition.
type DisruptionDirection struct {
	// Route and direction of travel combination identifier
	RouteDirectionID int `json:"route_direction_id"`

	// Direction of travel identifier
	DirectionID int `json:"direction_id"`

	// Name of direction of travel
	DirectionName string `json:"direction_name"`

	// Time of service to which disruption applies, in 24 hour clock format
	// (HH:MM:SS) AEDT/AEST; returns null if disruption applies to multiple (or no)
	// services
	ServiceTime string `json:"service_time"`
}

// DisruptionMode mirrors the spec's V3.DisruptionMode definition.
type DisruptionMode struct {
	// Name of disruption mode
	DisruptionModeName string `json:"disruption_mode_name"`

	// Disruption mode identifier
	DisruptionMode int `json:"disruption_mode"`
}

// DisruptionRoute mirrors the spec's V3.DisruptionRoute definition.
type DisruptionRoute struct {
	// Transport mode identifier
	RouteType int `json:"route_type"`

	// Route identifier
	RouteID int `json:"route_id"`

	// Name of route
	RouteName string `json:"route_name"`

	// Route number presented to public (i.e. not route_id)
	RouteNumber string `json:"route_number"`

	// GTFS Identifer of the route
	RouteGTFSID string `json:"route_gtfs_id"`

	// Direction of travel relevant to a disruption (if applicable)
	Direction *DisruptionDirection `json:"direction"`
}

// DisruptionStop mirrors the spec's V3.DisruptionStop definition.
type DisruptionStop struct {
	StopID   int    `json:"stop_id"`
	StopName string `json:"stop_name"`
}

// Disruptions mirrors the spec's V3.Disruptions definition.
type Disruptions struct {
	// Subset of disruption information applicable to multiple route_types
	General []Disruption `json:"general"`

	// Subset of disruption information applicable to metropolitan train
	MetroTrain []Disruption `json:"metro_train"`

	// Subset of disruption information applicable to metropolitan tram
	MetroTram []Disruption `json:"metro_tram"`

	// Subset of disruption information applicable to metropolitan bus
	MetroBus []Disruption `json:"metro_bus"`

	// Subset of disruption information applicable to V/Line train
	RegionalTrain []Disruption `json:"regional_train"`

	// Subset of disruption information applicable to V/Line coach
	RegionalCoach []Disruption `json:"regional_coach"`

	// Subset of disruption information applicable to regional bus
	RegionalBus []Disruption `json:"regional_bus"`

	// Subset of disruption information applicable to school bus
	SchoolBus []Disruption `json:"school_bus"`

	// Subset of disruption information applicable to telebus services
	Telebus []Disruption `json:"telebus"`

	// Subset of disruption information applicable to night bus
	NightBus []Disruption `json:"night_bus"`

	// Subset of disruption information applicable to ferry
	Ferry []Disruption `json:"ferry"`

	// Subset of disruption information applicable to interstate train
	InterstateTrain []Disruption `json:"interstate_train"`

	// Subset of disruption information applicable to skybus
	Skybus []Disruption `json:"skybus"`

	// Subset of disruption information applicable to taxi
	Taxi []Disruption `json:"taxi"`
}

// FareEstimateResult mirrors the spec's V3.FareEstimateResult definition.
type FareEstimateResult struct {
	IsEarlyBird             bool            `json:"IsEarlyBird"`
	IsJourneyInFreeTramZone bool            `json:"IsJourneyInFreeTramZone"`
	IsThisWeekendJourney    bool            `json:"IsThisWeekendJourney"`
	ZoneInfo                *ZoneInfo       `json:"ZoneInfo"`
	PassengerFares          []PassengerFare `json:"PassengerFares"`
}

// FareEstimateResultStatus mirrors the spec's V3.FareEstimateResultStatus
// definition.
type FareEstimateResultStatus struct {
	StatusCode int    `json:"StatusCode"`
	Message    string `json:"Message"`
}

// Interchange mirrors the spec's V3.Interchange definition: when two runs
// connect.
type Interchange struct {
	// The run that a vehicle was previously on
	Feeder *InterchangeRun `json:"feeder"`

	// The run that a vehicle will become
	Distributor *InterchangeRun `json:"distributor"`
}

// InterchangeRoute mirrors the spec's V3.InterchangeRoute definition:
// information about route interchange.
type InterchangeRoute struct {
	// Route identifier
	RouteID int `json:"route_id"`

	// Indicates whether the interchange information is shown to end users
	Advertised bool `json:"advertised"`
}

// InterchangeRun mirrors the spec's V3.InterchangeRun definition: feeder /
// Distributor details.
type InterchangeRun struct {
	// Run Identifier
	RunRef string `json:"run_ref"`

	// Route identifier
	RouteID int `json:"route_id"`

	// Stop identifier
	StopID int `json:"stop_id"`

	// Indicates whether the interchange information is shown to end users
	Advertised bool `json:"advertised"`

	// Indicates whether the direction for this run
	DirectionID int `json:"direction_id"`

	// Indicates the destination name
	DestinationName string `json:"destination_name"`
}

// Outlet mirrors the spec's V3.Outlet definition.
type Outlet struct {
	// The SLID / SPID
	OutletSlidSpid string `json:"outlet_slid_spid"`

	// The location name of the outlet
	OutletName string `json:"outlet_name"`

	// The business name of the outlet
	OutletBusiness string `json:"outlet_business"`

	// Geographic coordinate of latitude at outlet
	OutletLatitude float64 `json:"outlet_latitude"`

	// Geographic coordinate of longitude at outlet
	OutletLongitude float64 `json:"outlet_longitude"`

	// The city/municipality the outlet is in
	OutletSuburb string `json:"outlet_suburb"`

	// The postcode for the outlet
	OutletPostcode int `json:"outlet_postcode"`

	// The business hours on Monday
	OutletBusinessHourMon string `json:"outlet_business_hour_mon"`

	// The business hours on Tuesday
	OutletBusinessHourTue string `json:"outlet_business_hour_tue"`

	// The business hours on Wednesday
	OutletBusinessHourWed string `json:"outlet_business_hour_wed"`

	// The business hours on Thursday
	OutletBusinessHourThur string `json:"outlet_business_hour_thur"`

	// The business hours on Friday
	OutletBusinessHourFri string `json:"outlet_business_hour_fri"`

	// The business hours on Saturday
	OutletBusinessHourSat string `json:"outlet_business_hour_sat"`

	// The business hours on Sunday
	OutletBusinessHourSun string `json:"outlet_business_hour_sun"`

	// Any additional notes for the outlet such as 'Buy pre-loaded myki cards
	// only'. May be null/empty.
	OutletNotes string `json:"outlet_notes"`
}

// OutletGeolocation mirrors the spec's V3.OutletGeolocation definition.
type OutletGeolocation struct {
	// Distance of outlet from input location (in metres); returns 0 if no location
	// is input
	OutletDistance float64 `json:"outlet_distance"`

	// The SLID / SPID
	OutletSlidSpid string `json:"outlet_slid_spid"`

	// The location name of the outlet
	OutletName string `json:"outlet_name"`

	// The business name of the outlet
	OutletBusiness string `json:"outlet_business"`

	// Geographic coordinate of latitude at outlet
	OutletLatitude float64 `json:"outlet_latitude"`

	// Geographic coordinate of longitude at outlet
	OutletLongitude float64 `json:"outlet_longitude"`

	// The city/municipality the outlet is in
	OutletSuburb string `json:"outlet_suburb"`

	// The postcode for the outlet
	OutletPostcode int `json:"outlet_postcode"`

	// The business hours on Monday
	OutletBusinessHourMon string `json:"outlet_business_hour_mon"`

	// The business hours on Tuesday
	OutletBusinessHourTue string `json:"outlet_business_hour_tue"`

	// The business hours on Wednesday
	OutletBusinessHourWed string `json:"outlet_business_hour_wed"`

	// The business hours on Thursday
	OutletBusinessHourThur string `json:"outlet_business_hour_thur"`

	// The business hours on Friday
	OutletBusinessHourFri string `json:"outlet_business_hour_fri"`

	// The business hours on Saturday
	OutletBusinessHourSat string `json:"outlet_business_hour_sat"`

	// The business hours on Sunday
	OutletBusinessHourSun string `json:"outlet_business_hour_sun"`

	// Any additional notes for the outlet such as 'Buy pre-loaded myki cards
	// only'. May be null/empty.
	OutletNotes string `json:"outlet_notes"`
}

// PassengerFare mirrors the spec's V3.PassengerFare definition.
type PassengerFare struct {
	PassengerType       string  `json:"PassengerType"`
	Fare2HourPeak       float64 `json:"Fare2HourPeak"`
	Fare2HourOffPeak    float64 `json:"Fare2HourOffPeak"`
	FareDailyPeak       float64 `json:"FareDailyPeak"`
	FareDailyOffPeak    float64 `json:"FareDailyOffPeak"`
	Pass7Days           float64 `json:"Pass7Days"`
	Pass28To69DayPerDay float64 `json:"Pass28To69DayPerDay"`
	Pass70PlusDayPerDay float64 `json:"Pass70PlusDayPerDay"`
	WeekendCap          float64 `json:"WeekendCap"`
	HolidayCap          float64 `json:"HolidayCap"`
}

// PatternDeparture mirrors the spec's V3.PatternDeparture definition.
type PatternDeparture struct {
	// The stops to be skipped following the current departure in order.
	SkippedStops []StopModel `json:"skipped_stops"`

	// Stop identifier
	StopID int `json:"stop_id"`

	// Route identifier
	RouteID int `json:"route_id"`

	// Numeric trip/service run identifier. Defaults to -1 when run identifier is
	// Alphanumeric
	RunID int `json:"run_id"`

	// Alphanumeric trip/service run identifier
	RunRef string `json:"run_ref"`

	// Direction of travel identifier
	DirectionID int `json:"direction_id"`

	// Disruption information identifier(s)
	DisruptionIDs []int64 `json:"disruption_ids"`

	// Scheduled (i.e. timetabled) departure time and date in ISO 8601 UTC format
	ScheduledDepartureUTC *time.Time `json:"scheduled_departure_utc"`

	// Real-time estimate of departure time and date in ISO 8601 UTC format
	EstimatedDepartureUTC *time.Time `json:"estimated_departure_utc"`

	// Indicates if the metropolitan train service is at the platform at the time
	// of query; returns false for other modes
	AtPlatform bool `json:"at_platform"`

	// Platform number at stop (metropolitan train only; returns null for other
	// modes)
	PlatformNumber string `json:"platform_number"`

	// Flag indicating special condition for run (e.g. RR Reservations Required, GC
	// Guaranteed Connection, DOO Drop Off Only, PUO Pick Up Only, MO Mondays only,
	// TU Tuesdays only, WE Wednesdays only, TH Thursdays only, FR Fridays only, SS
	// School days only; ignore E flag)
	Flags string `json:"flags"`

	// Chronological sequence for the departures in a run. Order ascendingly by
	// this field to get chronological order (earliest first) of departures with
	// the same run_ref. NOTE, this field is not always N+1 or N-1 of the previous
	// or following departure. e.g 100, 200, 250, 300 instead of 1, 2, 3, 4
	DepartureSequence int `json:"departure_sequence"`

	// Additional descriptive text associated with the departure
	DepartureNote string `json:"departure_note"`
}

// ResultOutlet mirrors the spec's V3.ResultOutlet definition.
type ResultOutlet struct {
	// Distance of outlet from input location (in metres); returns 0 if no location
	// is input
	OutletDistance float64 `json:"outlet_distance"`

	// The SLID / SPID
	OutletSlidSpid string `json:"outlet_slid_spid"`

	// The location name of the outlet
	OutletName string `json:"outlet_name"`

	// The business name of the outlet
	OutletBusiness string `json:"outlet_business"`

	// Geographic coordinate of latitude at outlet
	OutletLatitude float64 `json:"outlet_latitude"`

	// Geographic coordinate of longitude at outlet
	OutletLongitude float64 `json:"outlet_longitude"`

	// The city/municipality the outlet is in
	OutletSuburb string `json:"outlet_suburb"`

	// The postcode for the outlet
	OutletPostcode int `json:"outlet_postcode"`

	// The business hours on Monday
	OutletBusinessHourMon string `json:"outlet_business_hour_mon"`

	// The business hours on Tuesday
	OutletBusinessHourTue string `json:"outlet_business_hour_tue"`

	// The business hours on Wednesday
	OutletBusinessHourWed string `json:"outlet_business_hour_wed"`

	// The business hours on Thursday
	OutletBusinessHourThur string `json:"outlet_business_hour_thur"`

	// The business hours on Friday
	OutletBusinessHourFri string `json:"outlet_business_hour_fri"`

	// The business hours on Saturday
	OutletBusinessHourSat string `json:"outlet_business_hour_sat"`

	// The business hours on Sunday
	OutletBusinessHourSun string `json:"outlet_business_hour_sun"`

	// Any additional notes for the outlet such as 'Buy pre-loaded myki cards
	// only'. May be null/empty.
	OutletNotes string `json:"outlet_notes"`
}

// ResultRoute mirrors the spec's V3.ResultRoute definition.
type ResultRoute struct {
	// Name of route
	RouteName string `json:"route_name"`

	// Route number presented to public (nb. not route_id)
	RouteNumber string `json:"route_number"`

	// Transport mode identifier
	RouteType int `json:"route_type"`

	// Route identifier
	RouteID int `json:"route_id"`

	// GTFS Identifer of the route
	RouteGTFSID string `json:"route_gtfs_id"`

	// Service status for the route (indicates disruptions)
	RouteServiceStatus *RouteServiceStatus `json:"route_service_status"`
}

// ResultStop mirrors the spec's V3.ResultStop definition.
type ResultStop struct {
	// Distance of stop from input location (in metres); returns 0 if no location
	// is input
	StopDistance float64 `json:"stop_distance"`

	// suburb of stop
	StopSuburb string `json:"stop_suburb"`

	// Transport mode identifier
	RouteType int `json:"route_type"`

	// List of routes travelling through the stop
	Routes []ResultRoute `json:"routes"`

	// Geographic coordinate of latitude at stop
	StopLatitude float64 `json:"stop_latitude"`

	// Geographic coordinate of longitude at stop
	StopLongitude float64 `json:"stop_longitude"`

	// Sequence of the stop on the route/run; return 0 when route_id or run_id not
	// specified. Order ascendingly by this field (when non zero) to get physical
	// order (earliest first) of stops on the route_id/run_id.
	StopSequence int `json:"stop_sequence"`

	// Stop identifier
	StopID int `json:"stop_id"`

	// Name of stop
	StopName string `json:"stop_name"`

	// Landmark in proximity of stop
	StopLandmark string `json:"stop_landmark"`
}

// RouteServiceStatus mirrors the spec's V3.RouteServiceStatus definition.
type RouteServiceStatus struct {
	Description string     `json:"description"`
	Timestamp   *time.Time `json:"timestamp"`
}

// RouteType mirrors the spec's V3.RouteType definition.
type RouteType struct {
	// Name of transport mode
	RouteTypeName string `json:"route_type_name"`

	// Transport mode identifier
	RouteType int `json:"route_type"`
}

// RouteWithStatus mirrors the spec's V3.RouteWithStatus definition.
type RouteWithStatus struct {
	// Service status for the route (indicates disruptions)
	RouteServiceStatus *RouteServiceStatus `json:"route_service_status"`

	// Transport mode identifier
	RouteType int `json:"route_type"`

	// Route identifier
	RouteID int `json:"route_id"`

	// Name of route
	RouteName string `json:"route_name"`

	// Route number presented to public (nb. not route_id)
	RouteNumber string `json:"route_number"`

	// GTFS Identifer of the route
	RouteGTFSID string `json:"route_gtfs_id"`

	// GeoPath of the route
	Geopath []map[string]any `json:"geopath"`
}

// Run mirrors the spec's V3.Run definition.
type Run struct {
	// Numeric trip/service run identifier. Defaults to -1 when run identifier is
	// Alphanumeric
	RunID int `json:"run_id"`

	// Alphanumeric trip/service run identifier
	RunRef string `json:"run_ref"`

	// Route identifier
	RouteID int `json:"route_id"`

	// Transport mode identifier
	RouteType int `json:"route_type"`

	// stop_id of final stop of run
	FinalStopID int `json:"final_stop_id"`

	// Name of destination of run
	DestinationName string `json:"destination_name"`

	// Status of metropolitan train run; returns "scheduled" for other modes
	Status string `json:"status"`

	// Direction of travel identifier
	DirectionID int `json:"direction_id"`

	// Chronological sequence of the trip/service run on the route in direction.
	// Order ascendingly by this field to get chronological order (earliest first)
	// of runs with the same route_id and direction_id.
	RunSequence int `json:"run_sequence"`

	// The number of remaining skipped/express stations for the run/service from a
	// stop
	ExpressStopCount int `json:"express_stop_count"`

	// Position of the trip/service run. Available for some Bus, Nightrider and
	// Train runs. May be null.
	VehiclePosition *VehiclePosition `json:"vehicle_position"`

	// Descriptor of the trip/service run. Only available for some runs. May be
	// null.
	VehicleDescriptor *VehicleDescriptor `json:"vehicle_descriptor"`

	// Geopath of the route
	Geopath []map[string]any `json:"geopath"`

	// Connection link between two runs
	Interchange *Interchange `json:"interchange"`

	// Additional descriptive text associated with the run
	RunNote string `json:"run_note"`

	// Allowed values: 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10.
	ExternalService int `json:"externalService"`
}

// Status mirrors the spec's V3.Status definition.
type Status struct {
	// API Version number
	Version string `json:"version"`

	// API system health status (0=offline, 1=online) Allowed values: 0, 1.
	Health int `json:"health"`
}

// StopAccessibility mirrors the spec's V3.StopAccessibility definition.
type StopAccessibility struct {
	// Indicates if there is lighting at the stop
	Lighting bool `json:"lighting"`

	// Indicates the platform number for xivic information (Platform 0 indicates
	// general stop facilities)
	PlatformNumber int `json:"platform_number"`

	// Indicates if there is at least one audio customer information at the
	// stop/platform
	AudioCustomerInformation bool `json:"audio_customer_information"`

	// Indicates if there is at least one accessible escalator at the stop/platform
	// that complies with the Disability Standards for Accessible Public Transport
	// under the Disability Discrimination Act (1992)
	Escalator bool `json:"escalator"`

	// Indicates if there is a hearing loop facility at the stop/platform
	HearingLoop bool `json:"hearing_loop"`

	// Indicates if there is an elevator at the stop/platform
	Lift bool `json:"lift"`

	// Indicates if there are stairs available in the stop
	Stairs bool `json:"stairs"`

	// Indicates if the stop is accessible
	StopAccessible bool `json:"stop_accessible"`

	// Indicates if there are tactile tiles (also known as tactile ground surface
	// indicators, or TGSIs) at the stop
	TactileGroundSurfaceIndicator bool `json:"tactile_ground_surface_indicator"`

	// Indicates if there is a general waiting area at the stop
	WaitingRoom bool `json:"waiting_room"`

	// Facilities relating to the accessibility of the stop by wheelchair
	Wheelchair *StopAccessibilityWheelchair `json:"wheelchair"`
}

// StopAccessibilityWheelchair mirrors the spec's V3.StopAccessibilityWheelchair
// definition.
type StopAccessibilityWheelchair struct {
	AccessibleRamp bool `json:"accessible_ramp"`

	// Indicates if there is at least one accessible parking spot at the stop that
	// complies with the Disability Standards for Accessible Public Transport under
	// the Disability Discrimination Act (1992)
	Parking bool `json:"parking"`

	// Indicates if there is at least one accessible telephone at the stop/platform
	// that complies with the Disability Standards for Accessible Public Transport
	// under the Disability Discrimination Act (1992)
	Telephone bool `json:"telephone"`

	// Indicates if there is at least one accessible toilet at the stop/platform
	// that complies with the Disability Standards for Accessible Public Transport
	// under the Disability Discrimination Act (1992)
	Toilet bool `json:"toilet"`

	// Indicates if there is at least one low ticket counter at the stop that
	// complies with the Disability Standards for Accessible Public Transport under
	// the Disability Discrimination Act (1992)
	LowTicketCounter bool `json:"low_ticket_counter"`

	// Indicates if there is a space for mobility device to board on or off a
	// transport mode
	Manouvering bool `json:"manouvering"`

	// Indicates if there is a raised platform to board a train
	RaisedPlatform bool `json:"raised_platform"`

	// Indicates if there are ramps (&lt;1:14) at the stop/platform
	Ramp bool `json:"ramp"`

	// Indicates if there is a path beyond the stop which is accessible
	SecondaryPath bool `json:"secondary_path"`

	// Indicates if there is shelter near the raised platform
	RaisedPlatformShelther bool `json:"raised_platform_shelther"`

	// Indicates if there are ramps (&gt;1:14) at the stop/platform
	SteepRamp bool `json:"steep_ramp"`
}

// StopAmenityDetails mirrors the spec's V3.StopAmenityDetails definition.
type StopAmenityDetails struct {
	// Indicates if there is a public toilet at or near the stop
	Toilet bool `json:"toilet"`

	// Indicates if there is a taxi rank at or near the stop
	TaxiRank bool `json:"taxi_rank"`

	// The number of free car parking spots at the stop
	CarParking string `json:"car_parking"`

	// Indicates if there are CCTV (i.e. closed circuit television) cameras at the
	// stop
	CCTV bool `json:"cctv"`
}

// StopDetails mirrors the spec's V3.StopDetails definition.
type StopDetails struct {
	// Disruption information identifier(s)
	DisruptionIDs []int64 `json:"disruption_ids"`

	// Type of metropolitan train station (i.e. "Premium", "Host" or "Unstaffed"
	// station); returns null for V/Line train
	StationType string `json:"station_type"`

	// The definition applicable to the station_type; returns null for V/Line train
	StationDescription string `json:"station_description"`

	// Transport mode identifier
	RouteType int `json:"route_type"`

	// Location details of the stop
	StopLocation *StopLocation `json:"stop_location"`

	// Amenity and facility details at the stop
	StopAmenities *StopAmenityDetails `json:"stop_amenities"`

	// Facilities relating to the accessibility of the stop
	StopAccessibility *StopAccessibility `json:"stop_accessibility"`

	// Staffing details for the stop
	StopStaffing *StopStaffing `json:"stop_staffing"`

	// Routes travelling through the stop
	Routes []map[string]any `json:"routes"`

	// Stop identifier
	StopID int `json:"stop_id"`

	// Name of stop
	StopName string `json:"stop_name"`

	// Landmark in proximity of stop
	StopLandmark string `json:"stop_landmark"`
}

// StopGeosearch mirrors the spec's V3.StopGeosearch definition.
type StopGeosearch struct {
	// Disruption information identifier(s)
	DisruptionIDs []int64 `json:"disruption_ids"`

	// Distance of stop from input location (in metres); returns 0 if no location
	// is input
	StopDistance float64 `json:"stop_distance"`

	// suburb of stop
	StopSuburb string `json:"stop_suburb"`

	// Name of stop
	StopName string `json:"stop_name"`

	// Stop identifier
	StopID int `json:"stop_id"`

	// Transport mode identifier
	RouteType int `json:"route_type"`

	// List of routes travelling through the stop
	Routes []map[string]any `json:"routes"`

	// Geographic coordinate of latitude at stop
	StopLatitude float64 `json:"stop_latitude"`

	// Geographic coordinate of longitude at stop
	StopLongitude float64 `json:"stop_longitude"`

	// Landmark in proximity of stop
	StopLandmark string `json:"stop_landmark"`

	// Sequence of the stop on the route/run; return 0 when route_id or run_id not
	// specified. Order ascendingly by this field (when non zero) to get physical
	// order (earliest first) of stops on the route_id/run_id.
	StopSequence int `json:"stop_sequence"`
}

// StopGps mirrors the spec's V3.StopGps definition.
type StopGps struct {
	// Geographic coordinate of latitude at stop
	Latitude float64 `json:"latitude"`

	// Geographic coordinate of longitude at stop
	Longitude float64 `json:"longitude"`
}

// StopLocation mirrors the spec's V3.StopLocation definition.
type StopLocation struct {
	// GPS coordinates of the stop
	GPS *StopGps `json:"gps"`
}

// StopModel mirrors the spec's V3.StopModel definition.
type StopModel struct {
	// Distance of stop from input location (in metres); returns 0 if no location
	// is input
	StopDistance float64 `json:"stop_distance"`

	// suburb of stop
	StopSuburb string `json:"stop_suburb"`

	// Name of stop
	StopName string `json:"stop_name"`

	// Stop identifier
	StopID int `json:"stop_id"`

	// Transport mode identifier
	RouteType int `json:"route_type"`

	// Geographic coordinate of latitude at stop
	StopLatitude float64 `json:"stop_latitude"`

	// Geographic coordinate of longitude at stop
	StopLongitude float64 `json:"stop_longitude"`

	// Landmark in proximity of stop
	StopLandmark string `json:"stop_landmark"`

	// Sequence of the stop on the route/run; return 0 when route_id or run_id not
	// specified. Order ascendingly by this field (when non zero) to get physical
	// order (earliest first) of stops on the route_id/run_id.
	StopSequence int `json:"stop_sequence"`
}

// StopOnRoute mirrors the spec's V3.StopOnRoute definition.
type StopOnRoute struct {
	// Disruption information identifier(s)
	DisruptionIDs []int64 `json:"disruption_ids"`

	// suburb of stop
	StopSuburb string `json:"stop_suburb"`

	// Transport mode identifier
	RouteType int `json:"route_type"`

	// Geographic coordinate of latitude at stop
	StopLatitude float64 `json:"stop_latitude"`

	// Geographic coordinate of longitude at stop
	StopLongitude float64 `json:"stop_longitude"`

	// Sequence of the stop on the route/run; return 0 when route_id or run_id not
	// specified. Order ascendingly by this field (when non zero) to get physical
	// order (earliest first) of stops on the route_id/run_id.
	StopSequence int `json:"stop_sequence"`

	// Stop ticket information
	StopTicket *StopTicket `json:"stop_ticket"`

	// Interchange information for connecting routes at this stop
	Interchange []InterchangeRoute `json:"interchange"`

	// Stop identifier
	StopID int `json:"stop_id"`

	// Name of stop
	StopName string `json:"stop_name"`

	// Landmark in proximity of stop
	StopLandmark string `json:"stop_landmark"`
}

// StopStaffing mirrors the spec's V3.StopStaffing definition.
type StopStaffing struct {
	// Stop staffing hours
	FriAmFrom string `json:"fri_am_from"`

	// Stop staffing hours
	FriAmTo string `json:"fri_am_to"`

	// Stop staffing hours
	FriPmFrom string `json:"fri_pm_from"`

	// Stop staffing hours
	FriPmTo string `json:"fri_pm_to"`

	// Stop staffing hours
	MonAmFrom string `json:"mon_am_from"`

	// Stop staffing hours
	MonAmTo string `json:"mon_am_to"`

	// Stop staffing hours
	MonPmFrom string `json:"mon_pm_from"`

	// Stop staffing hours
	MonPmTo string `json:"mon_pm_to"`

	// Stop staffing hours
	PhAdditionalText string `json:"ph_additional_text"`

	// Stop staffing hours
	PhFrom string `json:"ph_from"`

	// Stop staffing hours
	PhTo string `json:"ph_to"`

	// Stop staffing hours
	SatAmFrom string `json:"sat_am_from"`

	// Stop staffing hours
	SatAmTo string `json:"sat_am_to"`

	// Stop staffing hours
	SatPmFrom string `json:"sat_pm_from"`

	// Stop staffing hours
	SatPmTo string `json:"sat_pm_to"`

	// Stop staffing hours
	SunAmFrom string `json:"sun_am_from"`

	// Stop staffing hours
	SunAmTo string `json:"sun_am_to"`

	// Stop staffing hours
	SunPmFrom string `json:"sun_pm_from"`

	// Stop staffing hours
	SunPmTo string `json:"sun_pm_to"`

	// Stop staffing hours
	ThuAmFrom string `json:"thu_am_from"`

	// Stop staffing hours
	ThuAmTo string `json:"thu_am_to"`

	// Stop staffing hours
	ThuPmFrom string `json:"thu_pm_from"`

	// Stop staffing hours
	ThuPmTo string `json:"thu_pm_to"`

	// Stop staffing hours
	TueAmFrom string `json:"tue_am_from"`

	// Stop staffing hours
	TueAmTo string `json:"tue_am_to"`

	// Stop staffing hours
	TuePmFrom string `json:"tue_pm_from"`

	// Stop staffing hours
	TuePmTo string `json:"tue_pm_to"`

	// Stop staffing hours
	WedAmFrom string `json:"wed_am_from"`

	// Stop staffing hours
	WedAmTo string `json:"wed_am_to"`

	// Stop staffing hours
	WedPmFrom string `json:"wed_pm_from"`

	// Stop staffing hours
	WedPmTo string `json:"wed_pm_To"`
}

// StopTicket mirrors the spec's V3.StopTicket definition.
type StopTicket struct {
	// Indicates the ticket type for the stop (myki, paper or both)
	TicketType string `json:"ticket_type"`

	// Description of the zone
	Zone string `json:"zone"`

	// Indicates whether the stop is inside the free fare zone
	IsFreeFareZone bool `json:"is_free_fare_zone"`

	TicketMachine    bool  `json:"ticket_machine"`
	TicketChecks     bool  `json:"ticket_checks"`
	VlineReservation bool  `json:"vline_reservation"`
	TicketZones      []int `json:"ticket_zones"`
}

// StoppingPatternStop mirrors the spec's V3.StoppingPatternStop definition.
type StoppingPatternStop struct {
	// Stop ticket information
	StopTicket *StopTicket `json:"stop_ticket"`

	// Distance of stop from input location (in metres); returns 0 if no location
	// is input
	StopDistance float64 `json:"stop_distance"`

	// suburb of stop
	StopSuburb string `json:"stop_suburb"`

	// Name of stop
	StopName string `json:"stop_name"`

	// Stop identifier
	StopID int `json:"stop_id"`

	// Transport mode identifier
	RouteType int `json:"route_type"`

	// Geographic coordinate of latitude at stop
	StopLatitude float64 `json:"stop_latitude"`

	// Geographic coordinate of longitude at stop
	StopLongitude float64 `json:"stop_longitude"`

	// Landmark in proximity of stop
	StopLandmark string `json:"stop_landmark"`

	// Sequence of the stop on the route/run; return 0 when route_id or run_id not
	// specified. Order ascendingly by this field (when non zero) to get physical
	// order (earliest first) of stops on the route_id/run_id.
	StopSequence int `json:"stop_sequence"`
}

// VehicleDescriptor mirrors the spec's V3.VehicleDescriptor definition.
type VehicleDescriptor struct {
	// Operator name of the vehicle such as "Metro Trains Melbourne", "Yarra
	// Trams", "Ventura Bus Line", "CDC" or "Sita Bus Lines" . May be null/empty.
	// Only available for train, tram, v/line and some bus runs.
	Operator string `json:"operator"`

	// Operator identifier of the vehicle such as "26094". May be null/empty. Only
	// available for some tram and bus runs.
	ID string `json:"id"`

	// Indicator if vehicle has a low floor. May be null. Only available for some
	// tram runs.
	LowFloor bool `json:"low_floor"`

	// Indicator if vehicle is air conditioned. May be null. Only available for
	// some tram runs.
	AirConditioned bool `json:"air_conditioned"`

	// Vehicle description such as "6 Car Comeng", "6 Car Xtrapolis", "3 Car
	// Comeng", "6 Car Siemens", "3 Car Siemens". May be null/empty. Only available
	// for some metropolitan train runs.
	Description string `json:"description"`

	// Supplier of vehicle descriptor data.
	Supplier string `json:"supplier"`

	// The length of the vehicle. Applies to CIS - Metro Trains
	Length string `json:"length"`
}

// VehiclePosition mirrors the spec's V3.VehiclePosition definition.
type VehiclePosition struct {
	// Geographic coordinate of latitude of the vehicle when known. May be null.
	// Only available for some bus runs.
	Latitude float64 `json:"latitude"`

	// Geographic coordinate of longitude of the vehicle when known. Only available
	// for some bus runs.
	Longitude float64 `json:"longitude"`

	// CIS - Metro Train Vehicle Location Easting coordinate
	Easting float64 `json:"easting"`

	// CIS - Metro Train Vehicle Location Northing coordinate
	Northing float64 `json:"northing"`

	// CIS - Metro Train Vehicle Location Direction
	Direction string `json:"direction"`

	// Compass bearing of the vehicle when known, clockwise from True North, i.e.,
	// 0 is North and 90 is East. May be null. Only available for some bus runs.
	Bearing float64 `json:"bearing"`

	// Supplier of vehicle position data.
	Supplier string `json:"supplier"`

	// Date and time that the vehicle position data was supplied.
	DatetimeUTC *time.Time `json:"datetime_utc"`

	// CIS - Metro Train Vehicle Location data expiry time
	ExpiryTime *time.Time `json:"expiry_time"`
}

// ZoneInfo mirrors the spec's V3.ZoneInfo definition.
type ZoneInfo struct {
	MinZone     int   `json:"MinZone"`
	MaxZone     int   `json:"MaxZone"`
	UniqueZones []int `json:"UniqueZones"`
}
