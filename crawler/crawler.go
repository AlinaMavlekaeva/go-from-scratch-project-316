package crawler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
)

var statuses = map[int]string{
	200: "ok",
	404: "not_found",
	500: "server_error",
}

func generateReport(a Analyzer) Report {
	return Report{
		RootURL:   a.Opts.URL,
		Depth:     a.Opts.Depth,
		CreatedAt: time.Now().UTC(),
		Pages:     getPages(a.Results),
	}
}
func getPages(results map[string]Page) []Page {
	pages := make([]Page, 0, len(results))
	for _, page := range results {
		pages = append(pages, page)
	}
	return pages
}

type (
	Report struct {
		RootURL   string    `json:"root_url"`
		Depth     int       `json:"depth"`
		CreatedAt time.Time `json:"generated_at"`
		Pages     []Page    `json:"pages"`
	}
	Page struct {
		URL            string `json:"url"`
		Depth          int    `json:"depth"`
		HTTPStatusCode int    `json:"http_status"`
		Status         string `json:"status"`
		Error          string `json:"error"`
	}
	Analyzer struct {
		Opts    Options
		Results map[string]Page
	}
	Options struct {
		URL         string `validate:"required,url"`
		Depth       int    `validate:"min=0"`
		Retries     int    `validate:"min=0"`
		Delay       time.Duration
		Timeout     time.Duration
		UserAgent   string
		Concurrency int `validate:"min=1"`
		IndentJSON  bool
		HTTPClient  *http.Client `validate:"required"`
	}
)

func (o Options) validate() error {
	validate := validator.New(validator.WithRequiredStructEnabled())
	return validate.Struct(o)
}

func (a *Analyzer) fetch(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	response, err := a.Opts.HTTPClient.Do(req)
	if err != nil {
		page := Page{
			URL:   url,
			Error: err.Error(),
		}
		a.Results[url] = page
		return nil
	}
	defer response.Body.Close()
	res := Page{
		URL:            url,
		HTTPStatusCode: response.StatusCode,
		Status:         statuses[response.StatusCode],
	}
	a.Results[url] = res
	return nil
}

func Analyze(ctx context.Context, opts Options) ([]byte, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}
	analyzer := Analyzer{Opts: opts, Results: make(map[string]Page)}
	err := analyzer.fetch(ctx, opts.URL)
	if err != nil {
		return nil, err
	}
	report := generateReport(analyzer)
	return json.Marshal(report)
}
