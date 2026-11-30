package services

import (
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// AnalyticsService records public card views and aggregates them,
// the port of the original Analytic model + dashboard charts.
type AnalyticsService struct{ DB *gorm.DB }

// NewAnalyticsService constructs the service.
func NewAnalyticsService(db *gorm.DB) *AnalyticsService { return &AnalyticsService{DB: db} }

// RecordView stores one analytics row for a card view. It mirrors the
// original's columns: session, uri, browser, device, os, ip, language.
func (s *AnalyticsService) RecordView(card *models.Vcard, session, uri, source, ip, lang string, ua string) {
	uaInfo := ParseUserAgent(ua)
	row := models.Analytic{
		VcardID:  card.ID,
		Session:  session,
		URI:      uri,
		Source:   source,
		Browser:  uaInfo.Browser,
		Device:   uaInfo.Device,
		OS:       uaInfo.OS,
		IP:       ip,
		Language: lang,
	}
	s.DB.Create(&row)
}

// DailyPoint is one day in the views-over-time series.
type DailyPoint struct {
	Date  string `json:"date"`
	Label string `json:"label"`
	Views int64  `json:"views"`
}

// Summary is the analytics payload rendered on the card analytics page.
type Summary struct {
	Total    int64        `json:"total"`
	Last14   int64        `json:"last_14_days"`
	Browsers []Breakdown  `json:"browsers"`
	Devices  []Breakdown  `json:"devices"`
	OSes     []Breakdown  `json:"operating_systems"`
	Daily    []DailyPoint `json:"daily"`
}

// Breakdown is a label/count pair.
type Breakdown struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
}

// SummaryForCard aggregates the analytics for one card.
func (s *AnalyticsService) SummaryForCard(cardID uint) Summary {
	summary := Summary{Daily: []DailyPoint{}, Browsers: []Breakdown{}, Devices: []Breakdown{}, OSes: []Breakdown{}}
	s.DB.Model(&models.Analytic{}).Where("vcard_id = ?", cardID).Count(&summary.Total)
	s.DB.Model(&models.Analytic{}).Where("vcard_id = ? AND created_at >= ?", cardID, time.Now().AddDate(0, 0, -14)).Count(&summary.Last14)

	// daily series for the last 14 days
	type row struct {
		Day   string
		Views int64
	}
	rows := []row{}
	s.DB.Model(&models.Analytic{}).
		Select("substr(created_at, 1, 10) AS day, count(*) AS views").
		Where("vcard_id = ? AND created_at >= ?", cardID, time.Now().AddDate(0, 0, -13)).
		Group("day").Find(&rows)
	byDay := map[string]int64{}
	for _, r := range rows {
		byDay[r.Day] = r.Views
	}
	for i := 13; i >= 0; i-- {
		day := time.Now().AddDate(0, 0, -i)
		key := day.Format("2006-01-02")
		summary.Daily = append(summary.Daily, DailyPoint{
			Date: key, Label: day.Format("Jan 2"), Views: byDay[key],
		})
	}

	fill := func(column string, out *[]Breakdown) {
		type b struct {
			Label string
			Count int64
		}
		bs := []b{}
		s.DB.Model(&models.Analytic{}).
			Select(column+" AS label, count(*) AS count").
			Where("vcard_id = ? AND "+column+" <> ''", cardID).
			Group(column).Order("count DESC").Limit(6).Find(&bs)
		for _, x := range bs {
			*out = append(*out, Breakdown{Label: x.Label, Count: x.Count})
		}
	}
	fill("browser", &summary.Browsers)
	fill("device", &summary.Devices)
	fill("operating_system", &summary.OSes)
	return summary
}

// SourceForRequest extracts a coarse referrer ("direct", "google", ...).
func SourceForRequest(referrer string) string {
	if referrer == "" {
		return "direct"
	}
	r := strings.ToLower(referrer)
	switch {
	case strings.Contains(r, "google"):
		return "google"
	case strings.Contains(r, "facebook") || strings.Contains(r, "fb.com"):
		return "facebook"
	case strings.Contains(r, "instagram"):
		return "instagram"
	case strings.Contains(r, "linkedin"):
		return "linkedin"
	case strings.Contains(r, "twitter") || strings.Contains(r, "t.co"):
		return "twitter"
	case strings.Contains(r, "bing"):
		return "bing"
	default:
		return "referral"
	}
}

// SessionFingerprint builds a coarse per-visitor session key.
func SessionFingerprint(ip, ua, lang string) string {
	return ip + "|" + ua + "|" + lang
}

// UAInfo is the parsed user agent.
type UAInfo struct {
	Browser string
	OS      string
	Device  string
}

// ParseUserAgent performs a tiny substring-based UA parse (the original used
// jenssegers/agent; we keep a dependency-light equivalent).
func ParseUserAgent(ua string) UAInfo {
	u := strings.ToLower(ua)
	info := UAInfo{Device: "desktop", Browser: "Other", OS: "Other"}

	switch {
	case strings.Contains(u, "edg/"):
		info.Browser = "Edge"
	case strings.Contains(u, "opr/") || strings.Contains(u, "opera"):
		info.Browser = "Opera"
	case strings.Contains(u, "chrome/") && !strings.Contains(u, "chromium"):
		info.Browser = "Chrome"
	case strings.Contains(u, "firefox/"):
		info.Browser = "Firefox"
	case strings.Contains(u, "safari/") && strings.Contains(u, "version/"):
		info.Browser = "Safari"
	case strings.Contains(u, "curl"):
		info.Browser = "curl"
	}

	switch {
	case strings.Contains(u, "windows"):
		info.OS = "Windows"
	case strings.Contains(u, "android"):
		info.OS = "Android"
	case strings.Contains(u, "iphone") || strings.Contains(u, "ipad") || strings.Contains(u, "mac os"):
		info.OS = "iOS/macOS"
	case strings.Contains(u, "macintosh"):
		info.OS = "macOS"
	case strings.Contains(u, "linux"):
		info.OS = "Linux"
	}

	switch {
	case strings.Contains(u, "ipad"):
		info.Device = "tablet"
	case strings.Contains(u, "mobi") || strings.Contains(u, "iphone") || strings.Contains(u, "android"):
		info.Device = "mobile"
	}
	return info
}
