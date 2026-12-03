package slackalerts_test

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/spatie/laravel-slack-alerts-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"
	"go.laravel.com/queuetest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

const webhook = "https://hooks.slack.test/default"

func newApp(t *testing.T, pkg *slackalerts.Package, options ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Routes: laravel.Routes{Bare: func(r *routing.Router, _ *config.Config) {
			r.Post("/alert", func(r *web.Request) *web.Response {
				if err := slackalerts.Message(r, "New subscriber"); err != nil {
					return web.Fail(err)
				}
				return web.Text("sent")
			})
		}},
	}, append([]laraveltest.Option{laraveltest.Env(map[string]string{"SLACK_ALERT_WEBHOOK": webhook})}, options...)...)
}

func TestMessageThroughHostRoute(t *testing.T) {
	client := newApp(t, slackalerts.New())
	slack := httpclienttest.New(client).Respond(webhook, httpclienttest.Text("ok")).PreventStrayRequests()
	client.Post("/alert", nil).AssertOK().AssertSee("sent")
	slack.AssertSentCount(1)
	slack.AssertSent(func(r *httpclienttest.Request) bool {
		return r.Method == http.MethodPost && r.URL == webhook && reflect.DeepEqual(r.Data(), map[string]any{"type": "mrkdwn", "text": "New subscriber"})
	})
}

func TestBlocksUsingDefaultWebhook(t *testing.T) {
	client := newApp(t, slackalerts.New())
	slack := httpclienttest.New(client).Respond(webhook, httpclienttest.Text("ok")).PreventStrayRequests()
	if err := slackalerts.Blocks(client.Context(), []map[string]any{
		{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": "New subscriber!"}},
	}); err != nil {
		t.Fatal(err)
	}
	slack.AssertSent(func(r *httpclienttest.Request) bool {
		return r.URL == webhook && reflect.DeepEqual(r.Data(), map[string]any{
			"blocks": []any{map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": "New subscriber!"}}},
		})
	})
	slack.AssertSentCount(1)
}

func TestRoutingBlocksAndLegacyOverrides(t *testing.T) {
	client := newApp(t, slackalerts.New(func(c *slackalerts.Config) { c.WebhookURLs["marketing"] = "https://hooks.slack.test/marketing" }))
	slack := httpclienttest.New(client).Respond("https://hooks.slack.test/*", httpclienttest.Text("ok")).PreventStrayRequests()
	ctx := client.Context()
	base := slackalerts.From(ctx)
	blocks := []map[string]any{{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": "*Hello*"}}}
	err := base.To("marketing").ToChannel("legacy").WithUsername("Alerts").WithIconURL("https://example.com/icon.png").WithIconEmoji(":smile:").Blocks(ctx, blocks)
	if err != nil {
		t.Fatal(err)
	}
	slack.AssertSent(func(r *httpclienttest.Request) bool {
		return r.URL == "https://hooks.slack.test/marketing" && reflect.DeepEqual(r.Data(), map[string]any{
			"blocks":  []any{map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": "*Hello*"}}},
			"channel": "legacy", "username": "Alerts", "icon_url": "https://example.com/icon.png", "icon_emoji": ":smile:",
		})
	})
	if err := base.To("https://hooks.slack.test/direct").Message(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if err := base.Message(ctx, "0"); err != nil {
		t.Fatal(err)
	}
	slack.AssertSent(func(r *httpclienttest.Request) bool {
		return r.URL == "https://hooks.slack.test/direct" && reflect.DeepEqual(r.Data(), map[string]any{"type": "mrkdwn", "text": ""})
	})
	slack.AssertSent(func(r *httpclienttest.Request) bool {
		return r.URL == webhook && reflect.DeepEqual(r.Data(), map[string]any{"type": "mrkdwn", "text": "0"})
	})
	slack.AssertSentCount(3)
}

func TestMissingDisabledAndInvalidWebhooks(t *testing.T) {
	for _, test := range []struct {
		name, url           string
		disabled, wantError bool
	}{
		{name: "missing"}, {name: "disabled", url: webhook, disabled: true}, {name: "invalid", url: "not a url", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := newApp(t, slackalerts.New(), laraveltest.Env(map[string]string{"SLACK_ALERT_WEBHOOK": test.url, "SLACK_ALERT_ENABLED": map[bool]string{true: "false", false: "true"}[test.disabled]}))
			slack := httpclienttest.New(client).PreventStrayRequests()
			err := slackalerts.Message(client.Context(), "Hello")
			if (err != nil) != test.wantError {
				t.Fatalf("error = %v", err)
			}
			slack.AssertNothingSent()
		})
	}
}

func TestQueueSelectionAndSyncBypass(t *testing.T) {
	client := newApp(t, slackalerts.New(), laraveltest.Env(map[string]string{"SLACK_ALERT_WEBHOOK": webhook, "SLACK_ALERT_QUEUE": "alerts"}))
	queued := queuetest.New(client)
	slack := httpclienttest.New(client).Respond(webhook, httpclienttest.Text("ok")).PreventStrayRequests()
	ctx := client.Context()
	if err := slackalerts.Message(ctx, "first"); err != nil {
		t.Fatal(err)
	}
	if err := slackalerts.From(ctx).OnQueue("urgent").Sync(false).Message(ctx, "second"); err != nil {
		t.Fatal(err)
	}
	queued.AssertPushed(func(j queuetest.Job[slackalerts.SendToSlackChannelJob]) bool {
		return j.Queue == "alerts" && *j.Job.Text == "first"
	})
	queued.AssertPushed(func(j queuetest.Job[slackalerts.SendToSlackChannelJob]) bool {
		return j.Queue == "urgent" && *j.Job.Text == "second"
	})
	slack.AssertNothingSent()
	if err := slackalerts.From(ctx).Sync(true).Message(ctx, "immediate"); err != nil {
		t.Fatal(err)
	}
	queued.AssertPushed(func(j queuetest.Job[slackalerts.SendToSlackChannelJob]) bool {
		return j.Connection == "sync" && j.Queue == "alerts" && *j.Job.Text == "immediate"
	})
	slack.AssertNothingSent()
}

type CustomJob struct {
	slackalerts.SendToSlackChannelJob
}

func (j CustomJob) Handle(ctx context.Context) error {
	j.Username = "Custom job"
	return j.SendToSlackChannelJob.Handle(ctx)
}
func (CustomJob) JobOptions() queue.Options { return queue.Options{Tries: 5} }

func TestCustomJobSurvivesQueueSerializationAndExecutes(t *testing.T) {
	client := newApp(t, slackalerts.New(func(c *slackalerts.Config) {
		c.WebhookURLs["default"] = "https://hooks.slack.test/override"
		c.Job = func(j slackalerts.SendToSlackChannelJob) slackalerts.Job { return CustomJob{SendToSlackChannelJob: j} }
	}))
	queued := queuetest.New(client)
	slack := httpclienttest.New(client).Respond("https://hooks.slack.test/override", httpclienttest.Text("ok")).PreventStrayRequests()
	if err := slackalerts.Message(client.Context(), "custom"); err != nil {
		t.Fatal(err)
	}
	jobs := queued.Pushed[CustomJob]()
	if len(jobs) != 1 {
		t.Fatalf("queued %d custom jobs", len(jobs))
	}
	client.Attempt(jobs[0].Job).AssertSucceeded()
	slack.AssertSent(func(r *httpclienttest.Request) bool {
		return r.URL == "https://hooks.slack.test/override" && r.Data()["username"] == "Custom job" && r.Data()["text"] == "custom"
	})
}

func TestSlackErrorsAreReturned(t *testing.T) {
	for _, status := range []int{400, 429, 500} {
		client := newApp(t, slackalerts.New())
		httpclienttest.New(client).Respond(webhook, httpclienttest.Status(status)).PreventStrayRequests()
		err := slackalerts.From(client.Context()).Sync(true).Message(client.Context(), "failed")
		var failure *httpclient.StatusError
		if !errors.As(err, &failure) || failure.Response.Status != status {
			t.Fatalf("status %d: %v", status, err)
		}
	}
}

func TestPackageCanBeReusedWithoutLeakingSettings(t *testing.T) {
	pkg := slackalerts.New()
	for _, url := range []string{webhook, "https://hooks.slack.test/second"} {
		client := newApp(t, pkg, laraveltest.Env(map[string]string{"SLACK_ALERT_WEBHOOK": url}))
		slack := httpclienttest.New(client).Respond(url, httpclienttest.Text("ok")).PreventStrayRequests()
		if err := slackalerts.Message(client.Context(), "isolated"); err != nil {
			t.Fatal(err)
		}
		slack.AssertSentCount(1)
	}
}
