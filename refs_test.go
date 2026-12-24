package asyncapi_test

import (
	"encoding/json/jsontext"
	"testing"

	"github.com/MarkRosemaker/asyncapi"
)

func TestReferences_Resolve(t *testing.T) {
	t.Parallel()

	doc, err := asyncapi.LoadFromFile("examples/v3.1/simple.yaml")
	if err != nil {
		t.Fatal(err)
	}

	channel := doc.Channels["userSignedup"]
	if channel.Value == nil {
		t.Fatal("the channel was not resolved")
	}

	// the message of the channel is a reference to a message of the components object
	msg := channel.Value.Messages["UserSignedUp"]
	if msg.Ref == nil {
		t.Fatal("expected the message to be given as a reference")
	}

	if msg.Value != doc.Components.Messages["UserSignedUp"].Value {
		t.Fatal("the message of the channel was not resolved")
	}

	// the operation refers to the message of the channel,
	// which in turn refers to the message of the components object
	op := doc.Operations["sendUserSignedup"]
	if got, want := len(op.Value.Messages), 1; got != want {
		t.Fatalf("got: %d messages, want: %d", got, want)
	}

	if op.Value.Messages[0].Value != msg.Value {
		t.Fatal("the message of the operation was not resolved")
	}

	// the operation refers to the channel
	if op.Value.Channel.Value != channel.Value {
		t.Fatal("the channel of the operation was not resolved")
	}
}

// TestReferences_Pointers: a reference is a JSON pointer in the fragment of a URI, so a key in it is escaped, and it
// leads through a Multi Format Schema Object by its schema.
func TestReferences_Pointers(t *testing.T) {
	t.Parallel()

	doc, err := asyncapi.LoadFromDataJSON([]byte(`{
  "asyncapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "channels": {
    "user/signedup": {"messages": {"m~1": {"payload": {}}}},
    "users/{id}": {}
  },
  "operations": {
    "a": {
      "action": "send",
      "channel": {"$ref": "#/channels/user~1signedup"},
      "messages": [{"$ref": "#/channels/user~1signedup/messages/m~01"}]
    },
    "b": {"action": "send", "channel": {"$ref": "#/channels/users~1%7Bid%7D"}},
    "c": {"action": "send", "channel": {"$ref": "#/channels/users~1{id}"}}
  },
  "components": {"schemas": {
    "Wrapped": {
      "schemaFormat": "application/vnd.aai.asyncapi;version=3.1.0",
      "schema": {"type": "object", "properties": {"id": {"type": "integer"}}}
    },
    "ID": {"$ref": "#/components/schemas/Wrapped/schema/properties/id"}
  }}
}`))
	if err != nil {
		t.Fatal(err)
	}

	for name, channel := range map[string]string{"a": "user/signedup", "b": "users/{id}", "c": "users/{id}"} {
		if got := doc.Operations[name].Value.Channel.Value; got != doc.Channels[channel].Value {
			t.Errorf("operation %s has channel %v, want %s", name, got, channel)
		}
	}

	if got := doc.Components.Schemas["ID"].Value.Schema.Type.String(); got != "integer" {
		t.Errorf("ID is a %s, want the integer within Wrapped", got)
	}
}

// TestLoad_Null: a null in a list is an error that says where it is.
func TestLoad_Null(t *testing.T) {
	t.Parallel()

	for fields, want := range map[string]string{
		`"channels": {"c": {"tags": [null]}}`:                       `channels["c"].tags[0]: must not be null`,
		`"channels": {"c": {"servers": [null]}}`:                    `channels["c"].servers[0]: must not be null`,
		`"components": {"schemas": {"A": {"allOf": [{}, null]}}}`:   `components.schemas["A"].allOf[1]: must not be null`,
		`"components": {"messages": {"m": {"traits": [null]}}}`:     `components.messages["m"].traits[0]: must not be null`,
		`"components": {"messages": {"m": {"examples": [null]}}}`:   `components.messages["m"].examples[0]: must not be null`,
		`"components": {"operations": {"o": {"security": [null]}}}`: `components.operations["o"].security[0]: must not be null`,
	} {
		doc, err := asyncapi.LoadFromDataJSON([]byte(`{"asyncapi": "3.1.0", "info": {"title": "t", "version": "1"}, ` + fields + `}`))
		if err == nil {
			err = doc.Validate()
		}

		if err == nil || err.Error() != want {
			t.Errorf("%s: got %v, want %s", fields, err, want)
		}
	}
}

// TestDocument_KeepsEmpty: what is given empty is written back, as it does not mean the same as leaving it out: an
// operation without messages takes every message of its channel, and one with none takes none.
func TestDocument_KeepsEmpty(t *testing.T) {
	t.Parallel()

	const want = `{"asyncapi":"3.1.0","info":{"title":"t","version":"1"},` +
		`"channels":{"c":{"messages":{"m":{"headers":{},"payload":{},"bindings":{}}}}},` +
		`"operations":{"o":{"action":"send","channel":{"$ref":"#/channels/c"},"messages":[],"reply":{}}},` +
		`"components":{"schemas":{"A":{"not":{},"items":{},"additionalProperties":{}}},` +
		`"securitySchemes":{"s":{"type":"oauth2","flows":{}}}}}`

	doc, err := asyncapi.LoadFromDataJSON([]byte(want))
	if err != nil {
		t.Fatal(err)
	}

	if err := doc.Validate(); err != nil {
		t.Fatal(err)
	}

	b, err := doc.ToJSON()
	if err != nil {
		t.Fatal(err)
	}

	got := jsontext.Value(b)
	if err := got.Compact(); err != nil {
		t.Fatal(err)
	}

	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestReferences_MustBeReference(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		doc  func(*asyncapi.Document)
		want string
	}{
		"channel of an operation": {
			func(d *asyncapi.Document) {
				d.Operations = asyncapi.Operations{"sendUserSignedup": {Value: &asyncapi.Operation{
					Action:  asyncapi.OperationActionSend,
					Channel: &asyncapi.ChannelRef{Value: &asyncapi.Channel{Address: "user/signedup"}},
				}}}
			},
			`operations["sendUserSignedup"].channel: ` + asyncapi.ErrMustBeReference.Error(),
		},
		"messages of an operation": {
			func(d *asyncapi.Document) {
				d.Operations = asyncapi.Operations{"sendUserSignedup": {Value: &asyncapi.Operation{
					Action: asyncapi.OperationActionSend,
					Channel: &asyncapi.ChannelRef{
						Ref: &asyncapi.Reference{Identifier: "#/channels/userSignedup"},
						// the reference was resolved when the document was loaded
						Value: &asyncapi.Channel{Address: "user/signedup"},
					},
					Messages: asyncapi.MessageRefList{{Value: &asyncapi.Message{Name: "userSignedUp"}}},
				}}}
			},
			`operations["sendUserSignedup"].messages[0]: ` + asyncapi.ErrMustBeReference.Error(),
		},
		"servers of a channel": {
			func(d *asyncapi.Document) {
				d.Channels["userSignedup"].Value.Servers = asyncapi.ServerRefList{
					{Value: &asyncapi.Server{Host: "example.com", Protocol: asyncapi.ProtocolKafka}},
				}
			},
			`channels["userSignedup"].servers[0]: ` + asyncapi.ErrMustBeReference.Error(),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			doc := minimalDocument()
			tc.doc(doc)

			err := doc.Validate()
			if err == nil {
				t.Fatal("expected error")
			}

			if err.Error() != tc.want {
				t.Fatalf("got: %v, want: %v", err, tc.want)
			}
		})
	}
}

func TestReferences_Unresolved(t *testing.T) {
	t.Parallel()

	// a reference that was never resolved is reported when validating
	doc := minimalDocument()
	doc.Channels["userSignedup"].Value.Messages = asyncapi.Messages{
		"UserSignedUp": {Ref: &asyncapi.Reference{Identifier: "#/components/messages/UserSignedUp"}},
	}

	err := doc.Validate()
	if err == nil {
		t.Fatal("expected error")
	}

	want := `channels["userSignedup"].messages["UserSignedUp"]: ` +
		`#/components/messages/UserSignedUp (*asyncapi.Message) was not resolved`
	if err.Error() != want {
		t.Fatalf("got: %v, want: %v", err, want)
	}
}

func TestReference_Validate(t *testing.T) {
	t.Parallel()

	r := &asyncapi.Reference{}
	if err := r.Validate(); err == nil {
		t.Fatal("expected error")
	} else if want := "$ref is required"; err.Error() != want {
		t.Fatalf("got: %v, want: %v", err, want)
	}

	r.Identifier = "#/components/messages/UserSignedUp"
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
}
