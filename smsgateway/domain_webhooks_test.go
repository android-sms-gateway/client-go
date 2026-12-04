package smsgateway_test

import (
	"errors"
	"testing"

	"github.com/android-sms-gateway/client-go/smsgateway"
)

// TestIsValidEventType tests the IsValidEventType function.
func TestIsValidEventType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		e    smsgateway.WebhookEvent
		want bool
	}{
		{
			name: "Valid event type",
			e:    smsgateway.WebhookEventSmsDelivered,
			want: true,
		},
		{
			name: "Valid legacy sms:sent event type",
			e:    smsgateway.WebhookEventSmsSent,
			want: true,
		},
		{
			name: "Valid new message:sent event type",
			e:    smsgateway.WebhookEventMessageSent,
			want: true,
		},
		{
			name: "Valid new message:delivered event type",
			e:    smsgateway.WebhookEventMessageDelivered,
			want: true,
		},
		{
			name: "Valid new message:failed event type",
			e:    smsgateway.WebhookEventMessageFailed,
			want: true,
		},
		{
			name: "Valid new message:cancelled event type",
			e:    smsgateway.WebhookEventMessageCancelled,
			want: true,
		},
		{
			name: "Invalid event type",
			e:    "invalid:event",
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := smsgateway.IsValidWebhookEvent(tt.e); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestWebhookEventTypes tests that the event types returned by
// WebhookEventTypes are all valid, unique, number 18, and include both the
// legacy sms:* and the new message:* outgoing event names.
func TestWebhookEventTypes(t *testing.T) {
	t.Parallel()

	const wantCount = 18

	types := smsgateway.WebhookEventTypes()
	if len(types) != wantCount {
		t.Errorf("WebhookEventTypes() returned %d types, want %d", len(types), wantCount)
	}

	seen := make(map[smsgateway.WebhookEvent]struct{}, len(types))
	for _, v := range types {
		if !smsgateway.IsValidWebhookEvent(v) {
			t.Errorf("event type %s is not valid", v)
		}
		if _, dup := seen[v]; dup {
			t.Errorf("event type %s is duplicated", v)
		}
		seen[v] = struct{}{}
	}

	want := []smsgateway.WebhookEvent{
		"message:sent",
		"message:delivered",
		"message:failed",
		"message:cancelled",
		"sms:sent",
		"sms:delivered",
		"sms:failed",
		"sms:cancelled",
	}
	for _, v := range want {
		if _, ok := seen[v]; !ok {
			t.Errorf("WebhookEventTypes() missing %s", v)
		}
	}
}

// TestWebhookEventConstants pins the byte-exact values of the outgoing
// message/sms event constants so the legacy names are retained and the new
// message:* names are distinct.
func TestWebhookEventConstants(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		got  smsgateway.WebhookEvent
		want string
	}{
		{name: "message:sent", got: smsgateway.WebhookEventMessageSent, want: "message:sent"},
		{name: "message:delivered", got: smsgateway.WebhookEventMessageDelivered, want: "message:delivered"},
		{name: "message:failed", got: smsgateway.WebhookEventMessageFailed, want: "message:failed"},
		{name: "message:cancelled", got: smsgateway.WebhookEventMessageCancelled, want: "message:cancelled"},
		{name: "sms:sent", got: smsgateway.WebhookEventSmsSent, want: "sms:sent"},
		{name: "sms:delivered", got: smsgateway.WebhookEventSmsDelivered, want: "sms:delivered"},
		{name: "sms:failed", got: smsgateway.WebhookEventSmsFailed, want: "sms:failed"},
		{name: "sms:cancelled", got: smsgateway.WebhookEventSmsCancelled, want: "sms:cancelled"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.got != tt.want {
				t.Errorf("constant = %q, want %q", tt.got, tt.want)
			}
		})
	}
}

// TestWebhook_Validate tests the Validate method of the Webhook struct.
func TestWebhook_Validate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		webhook smsgateway.Webhook
		wantErr bool
		err     error
	}{
		{
			name: "Valid webhook with HTTPS URL",
			webhook: smsgateway.Webhook{
				ID:    "test-id",
				URL:   "https://example.com/webhook",
				Event: smsgateway.WebhookEventSmsReceived,
			},
			wantErr: false,
		},
		{
			name: "Invalid event type",
			webhook: smsgateway.Webhook{
				ID:    "test-id",
				URL:   "https://example.com/webhook",
				Event: "invalid:event",
			},
			wantErr: true,
			err:     smsgateway.ErrValidationFailed,
		},
		{
			name: "Non-HTTPS URL",
			webhook: smsgateway.Webhook{
				ID:    "test-id",
				URL:   "http://example.com/webhook",
				Event: smsgateway.WebhookEventSmsReceived,
			},
			wantErr: true,
			err:     smsgateway.ErrValidationFailed,
		},
		{
			name: "Empty URL",
			webhook: smsgateway.Webhook{
				ID:    "test-id",
				URL:   "",
				Event: smsgateway.WebhookEventSmsReceived,
			},
			wantErr: true,
			err:     smsgateway.ErrValidationFailed,
		},
		{
			name: "Valid webhook with sms:sent event",
			webhook: smsgateway.Webhook{
				ID:    "test-id",
				URL:   "https://example.com/webhook",
				Event: smsgateway.WebhookEventSmsSent,
			},
			wantErr: false,
		},
		{
			name: "Valid webhook with sms:delivered event",
			webhook: smsgateway.Webhook{
				ID:    "test-id",
				URL:   "https://example.com/webhook",
				Event: smsgateway.WebhookEventSmsDelivered,
			},
			wantErr: false,
		},
		{
			name: "Valid webhook with sms:failed event",
			webhook: smsgateway.Webhook{
				ID:    "test-id",
				URL:   "https://example.com/webhook",
				Event: smsgateway.WebhookEventSmsFailed,
			},
			wantErr: false,
		},
		{
			name: "Valid webhook with system:ping event",
			webhook: smsgateway.Webhook{
				ID:    "test-id",
				URL:   "https://example.com/webhook",
				Event: smsgateway.WebhookEventSystemPing,
			},
			wantErr: false,
		},
		{
			name: "URL with uppercase HTTPS",
			webhook: smsgateway.Webhook{
				ID:    "test-id",
				URL:   "HTTPS://example.com/webhook",
				Event: smsgateway.WebhookEventSmsReceived,
			},
			wantErr: false,
		},
		{
			name: "FTP URL",
			webhook: smsgateway.Webhook{
				ID:    "test-id",
				URL:   "ftp://example.com/webhook",
				Event: smsgateway.WebhookEventSmsReceived,
			},
			wantErr: true,
			err:     smsgateway.ErrValidationFailed,
		},
		{
			name: "Malformed URL",
			webhook: smsgateway.Webhook{
				ID:    "test-id",
				URL:   "https:/example.com",
				Event: smsgateway.WebhookEventSmsReceived,
			},
			wantErr: true,
			err:     smsgateway.ErrValidationFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.webhook.Validate()

			// Check if an error was expected
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// If we expected an error, check the error message
			if tt.wantErr && !errors.Is(err, tt.err) {
				t.Errorf("Validate() error message = %v, want %v", err.Error(), tt.err)
			}
		})
	}
}
