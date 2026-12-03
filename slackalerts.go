// Package slackalerts sends queued Slack alerts from Laravel Go.
package slackalerts

import (
	"context"
	"fmt"
	"maps"
	"net/url"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
	"go.laravel.com/queue"
)

// Job is a serializable Laravel queued job.
type Job interface {
	Handle(context.Context) error
}

// Config holds application-scoped settings. Job must always return the same
// concrete job type, including when called with an empty payload at registration.
type Config struct {
	Enabled     bool
	WebhookURLs map[string]string
	Queue       string
	Job         func(SendToSlackChannelJob) Job
}

// Package registers Slack alerts and the configured job type.
type Package struct{ configure []func(*Config) }

// New applies configuration callbacks after environment defaults.
func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

// Register installs fresh application-scoped settings and queue registrations.
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := Config{
		Enabled:     app.Env().Bool("SLACK_ALERT_ENABLED", true),
		WebhookURLs: map[string]string{"default": app.Env().String("SLACK_ALERT_WEBHOOK", "")},
		Queue:       app.Env().String("SLACK_ALERT_QUEUE", "default"),
		Job:         func(j SendToSlackChannelJob) Job { return j },
	}
	for _, configure := range p.configure {
		configure(&cfg)
	}
	if cfg.Job == nil {
		return fmt.Errorf("slackalerts: job factory must not be nil")
	}
	cfg.WebhookURLs = maps.Clone(cfg.WebhookURLs)
	app.Jobs(cfg.Job(SendToSlackChannelJob{}))
	app.Services(&cfg)
	return nil
}

// Alert is a reusable value builder. Its methods return independent copies.
type Alert struct {
	config  *Config
	webhook string
	queue   string
	sync    bool
	payload SendToSlackChannelJob
}

// From starts an alert using the settings in ctx's application.
func From(ctx context.Context) Alert {
	cfg := laravel.ServicesOf[*Config](ctx)
	return Alert{config: cfg, webhook: "default", queue: cfg.Queue}
}

// Message queues a text alert using the default webhook.
func Message(ctx context.Context, text string) error { return From(ctx).Message(ctx, text) }

// Blocks queues a Block Kit alert using the default webhook.
func Blocks(ctx context.Context, blocks []map[string]any) error {
	return From(ctx).Blocks(ctx, blocks)
}

// To selects a configured webhook name or a direct HTTP(S) webhook URL.
func (a Alert) To(webhook string) Alert { a.webhook = webhook; return a }

// ToChannel sets the channel override supported by legacy Slack webhooks.
func (a Alert) ToChannel(channel string) Alert { a.payload.Channel = channel; return a }

// OnQueue overrides the configured queue.
func (a Alert) OnQueue(name string) Alert { a.queue = name; return a }

// Sync selects immediate execution instead of queued dispatch.
func (a Alert) Sync(sync bool) Alert { a.sync = sync; return a }

// WithUsername sets a legacy webhook's display name.
func (a Alert) WithUsername(name string) Alert { a.payload.Username = name; return a }

// WithIconURL sets a legacy webhook's icon URL.
func (a Alert) WithIconURL(url string) Alert { a.payload.IconURL = url; return a }

// WithIconEmoji sets a legacy webhook's icon emoji.
func (a Alert) WithIconEmoji(emoji string) Alert { a.payload.IconEmoji = emoji; return a }

// Message dispatches a text alert. An empty string remains a text payload.
func (a Alert) Message(ctx context.Context, text string) error {
	a.payload.Text = &text
	return a.dispatch(ctx)
}

// Blocks dispatches a Slack Block Kit payload containing JSON-serializable values.
func (a Alert) Blocks(ctx context.Context, blocks []map[string]any) error {
	if blocks == nil {
		blocks = []map[string]any{}
	}
	a.payload.Blocks = blocks
	return a.dispatch(ctx)
}

func (a Alert) dispatch(ctx context.Context) error {
	if !a.config.Enabled {
		return nil
	}
	webhook := a.webhook
	if !validURL(webhook) {
		webhook = a.config.WebhookURLs[webhook]
	}
	if webhook == "" {
		return nil
	}
	if !validURL(webhook) {
		return fmt.Errorf("slackalerts: invalid webhook URL for %q", a.webhook)
	}
	a.payload.WebhookURL = webhook
	job := a.config.Job(a.payload)
	dispatch := queue.From(ctx).OnQueue(a.queue)
	if a.sync {
		return dispatch.DispatchSync(ctx, job)
	}
	_, err := dispatch.Dispatch(ctx, job)
	return err
}

func validURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Hostname() != "" && (u.Scheme == "https" || u.Scheme == "http")
}

// SendToSlackChannelJob carries only serializable values. Embed it in a custom
// job to change JobOptions or Handle, and select that job with Config.Job.
type SendToSlackChannelJob struct {
	WebhookURL string           `json:"webhook_url"`
	Text       *string          `json:"text"`
	Blocks     []map[string]any `json:"blocks"`
	Channel    string           `json:"channel"`
	Username   string           `json:"username"`
	IconURL    string           `json:"icon_url"`
	IconEmoji  string           `json:"icon_emoji"`
}

// JobOptions allows three attempts, matching the PHP job's three-error limit.
func (SendToSlackChannelJob) JobOptions() queue.Options { return queue.Options{Tries: 3, MaxErrors: 3} }

// Handle posts the alert with Laravel's context-aware HTTP client.
func (j SendToSlackChannelJob) Handle(ctx context.Context) error {
	payload := map[string]any{}
	if j.Text != nil {
		payload["type"] = "mrkdwn"
		payload["text"] = *j.Text
	} else {
		payload["blocks"] = j.Blocks
	}
	for key, value := range map[string]string{"channel": j.Channel, "username": j.Username, "icon_url": j.IconURL, "icon_emoji": j.IconEmoji} {
		if value != "" {
			payload[key] = value
		}
	}
	_, err := httpclient.EnsureSuccessful().JSON(payload).Post(ctx, j.WebhookURL)
	return err
}

var _ laravel.Package = (*Package)(nil)
