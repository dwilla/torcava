package calendar

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

// Event represents a calendar event with simplified fields
type Event struct {
	ID          string
	Title       string
	Description string
	Location    string
	StartTime   time.Time
	EndTime     time.Time
	AllDay      bool
}

// Service wraps the Google Calendar API
type Service struct {
	calendarID string
	apiKey     string
	service    *calendar.Service
}

// NewService creates a new calendar service
// calendarID: your Google Calendar ID (e.g., "your-calendar@group.calendar.google.com")
// apiKey: your Google API key
func NewService(calendarID, apiKey string) (*Service, error) {
	if calendarID == "" || apiKey == "" {
		return nil, fmt.Errorf("calendar ID and API key are required")
	}

	ctx := context.Background()
	srv, err := calendar.NewService(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("unable to create calendar service: %w", err)
	}

	return &Service{
		calendarID: calendarID,
		apiKey:     apiKey,
		service:    srv,
	}, nil
}

// GetUpcomingEvents fetches upcoming events from the calendar
// maxResults: maximum number of events to return (0 for all)
func (s *Service) GetUpcomingEvents(maxResults int64) ([]Event, error) {
	if maxResults <= 0 {
		maxResults = 250 // Default max
	}

	now := time.Now().Format(time.RFC3339)

	events, err := s.service.Events.List(s.calendarID).
		ShowDeleted(false).
		SingleEvents(true).
		TimeMin(now).
		MaxResults(maxResults).
		OrderBy("startTime").
		Do()

	if err != nil {
		return nil, fmt.Errorf("unable to retrieve events: %w", err)
	}

	var result []Event
	for _, item := range events.Items {
		event := Event{
			ID:          item.Id,
			Title:       item.Summary,
			Description: item.Description,
			Location:    item.Location,
		}

		// Parse start time
		if item.Start.DateTime != "" {
			// Event with specific time
			startTime, err := time.Parse(time.RFC3339, item.Start.DateTime)
			if err != nil {
				log.Printf("Error parsing start time for event %s: %v", item.Summary, err)
				continue
			}
			event.StartTime = startTime
			event.AllDay = false
		} else if item.Start.Date != "" {
			// All-day event
			startTime, err := time.Parse("2006-01-02", item.Start.Date)
			if err != nil {
				log.Printf("Error parsing start date for event %s: %v", item.Summary, err)
				continue
			}
			event.StartTime = startTime
			event.AllDay = true
		}

		// Parse end time
		if item.End.DateTime != "" {
			endTime, err := time.Parse(time.RFC3339, item.End.DateTime)
			if err != nil {
				log.Printf("Error parsing end time for event %s: %v", item.Summary, err)
				continue
			}
			event.EndTime = endTime
		} else if item.End.Date != "" {
			endTime, err := time.Parse("2006-01-02", item.End.Date)
			if err != nil {
				log.Printf("Error parsing end date for event %s: %v", item.Summary, err)
				continue
			}
			event.EndTime = endTime
		}

		result = append(result, event)
	}

	return result, nil
}

// GetEventsByDateRange fetches events within a specific date range
func (s *Service) GetEventsByDateRange(startDate, endDate time.Time, maxResults int64) ([]Event, error) {
	if maxResults <= 0 {
		maxResults = 250
	}

	timeMin := startDate.Format(time.RFC3339)
	timeMax := endDate.Format(time.RFC3339)

	events, err := s.service.Events.List(s.calendarID).
		ShowDeleted(false).
		SingleEvents(true).
		TimeMin(timeMin).
		TimeMax(timeMax).
		MaxResults(maxResults).
		OrderBy("startTime").
		Do()

	if err != nil {
		return nil, fmt.Errorf("unable to retrieve events: %w", err)
	}

	var result []Event
	for _, item := range events.Items {
		event := Event{
			ID:          item.Id,
			Title:       item.Summary,
			Description: item.Description,
			Location:    item.Location,
		}

		// Parse times (same logic as GetUpcomingEvents)
		if item.Start.DateTime != "" {
			startTime, _ := time.Parse(time.RFC3339, item.Start.DateTime)
			event.StartTime = startTime
			event.AllDay = false
		} else if item.Start.Date != "" {
			startTime, _ := time.Parse("2006-01-02", item.Start.Date)
			event.StartTime = startTime
			event.AllDay = true
		}

		if item.End.DateTime != "" {
			endTime, _ := time.Parse(time.RFC3339, item.End.DateTime)
			event.EndTime = endTime
		} else if item.End.Date != "" {
			endTime, _ := time.Parse("2006-01-02", item.End.Date)
			event.EndTime = endTime
		}

		result = append(result, event)
	}

	return result, nil
}
