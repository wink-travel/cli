package generate

import "testing"

func TestCommandName(t *testing.T) {
	for _, c := range []struct{ group, tag, id, resource, verb string }{
		// As in the specs.
		{"webhooks", "Webhook", "list-webhooks", "", "list"},
		{"webhooks", "Webhook events", "show-event", "event", "show"},
		// Singular or plural, a word of the group is not said twice. The verb is worked out first.
		{"webhooks", "Webhook", "list-webhook-event-types", "", "list-event-types"},
		{"webhooks", "Webhook deliveries", "redeliver-dead", "delivery", "redeliver-dead"},
		{"extranet", "Guest Room", "create-draft-guest-room", "guest-room", "create-draft"},
		{"social", "Social Post", "show-managed-social-post", "post", "show-managed-social-post"},
		{"channel-manager", "Channel Manager", "ping", "", "ping"},
		{"settings", "Manager", "accept-manager-invite", "manager", "accept-invite"},
		// Made up.
		{"user", "Booking", "show-bookings-by-state", "booking", "list-by-state"},
		{"user", "Sales", "show-sales", "sale", "list"},
		{"user", "Booking", "load-booking_2", "booking", "show"},
		{"extranet", "Thing", "do-thing-as-extranet", "thing", "do"},
		{"user", "Analytics", "show-analytics", "analytics", "show"},
		{"user", "Class", "show-classes", "class", "list"},
		{"user", "Category", "show-categories", "category", "list"},
		{"user", "Room", "showRooms", "room", "list"},
		// The first word stays, also when it is the resource.
		{"user", "Book", "book", "book", "book"},
	} {
		resource, verb := commandName(c.group, c.tag, c.id)
		if resource != c.resource || verb != c.verb {
			t.Errorf("%s, %q, %s: %q %q, want %q %q", c.group, c.tag, c.id, resource, verb, c.resource, c.verb)
		}
	}
}

func TestFlagLabel(t *testing.T) {
	for parameter, want := range map[string]string{
		"roomTypeIdentifier": "room-type", "geoNameId": "geo-name", "identifier": "identifier",
		"id": "id", "idOrCode": "id-or-code", "urlName": "url-name",
	} {
		if got := flagLabel(parameter); got != want {
			t.Errorf("%s: %q, want %q", parameter, got, want)
		}
	}
}
