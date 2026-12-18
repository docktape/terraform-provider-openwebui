package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type fakePrivate map[string][]byte

func (f fakePrivate) SetKey(_ context.Context, key string, value []byte) diag.Diagnostics {
	f[key] = value
	return nil
}

func (f fakePrivate) GetKey(_ context.Context, key string) ([]byte, diag.Diagnostics) {
	return f[key], nil
}

func TestKeepConfiguredContent(t *testing.T) {
	ctx := context.Background()
	configured := "class Tools:\n    def hi(self): pass\n"
	normalised := "class Tools:\n    async def hi(self): pass\n"

	priv := fakePrivate{}
	if d := rememberServerContent(ctx, priv, normalised); d.HasError() {
		t.Fatalf("remember: %v", d)
	}

	// Server copy unchanged since the last write: keep the configured text.
	got, _ := keepConfiguredContent(ctx, priv, types.StringValue(configured), types.StringValue(normalised))
	if got.ValueString() != configured {
		t.Fatalf("expected configured content to be kept, got %q", got.ValueString())
	}

	// Edited out of band: surface the server's content as drift.
	edited := normalised + "# edited\n"
	got, _ = keepConfiguredContent(ctx, priv, types.StringValue(configured), types.StringValue(edited))
	if got.ValueString() != edited {
		t.Fatalf("expected drift to surface, got %q", got.ValueString())
	}

	// Nothing recorded (import, older state): take the server's content.
	got, _ = keepConfiguredContent(ctx, fakePrivate{}, types.StringValue(configured), types.StringValue(normalised))
	if got.ValueString() != normalised {
		t.Fatalf("expected server content without a record, got %q", got.ValueString())
	}

	// Identical content passes straight through.
	got, _ = keepConfiguredContent(ctx, priv, types.StringValue(normalised), types.StringValue(normalised))
	if got.ValueString() != normalised {
		t.Fatalf("expected identical content, got %q", got.ValueString())
	}
}

func TestRememberServerContentSkipsEmpty(t *testing.T) {
	priv := fakePrivate{}
	if d := rememberServerContent(context.Background(), priv, ""); d.HasError() {
		t.Fatalf("unexpected diagnostics: %v", d)
	}
	if len(priv) != 0 {
		t.Fatalf("expected nothing recorded for empty content, got %v", priv)
	}
}
