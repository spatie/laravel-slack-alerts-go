# Changelog

## 0.1.1 - 2026-12-03

- Match the PHP README's structure and wording, adapting setup, examples and testing for Laravel Go.
- Add `slackalerts.Blocks(ctx, blocks)` to send blocks without creating a builder.
- Explain explicit package registration, configuration overrides and native queue behavior.

## 0.1.0 - 2026-12-03

- Port Laravel Slack Alerts to Laravel Go with named and direct webhooks, text and Block Kit messages, queue routing, synchronous dispatch and legacy identity overrides.
- Allow replacing the registered queued job through a factory.
- Add HTTP-faked integration tests and public documentation.
