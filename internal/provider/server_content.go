package provider

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// serverContentKey is the private-state key holding a hash of the content the
// server returned the last time this provider wrote or refreshed the resource.
const serverContentKey = "server_content_sha256"

// Open WebUI normalises plugin source on save (for example plain `def` tool
// methods become `async def`), so the content it returns can differ from what
// the configuration asked for. Terraform requires the applied value to equal
// the planned one, and the next refresh would show a permanent diff. The
// configuration stays authoritative: state keeps the configured text while the
// server's content is unchanged since the last write, and a real out-of-band
// edit (a different hash) is surfaced as drift.

type privateStateWriter interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

type privateStateReader interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

func hashServerContent(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// rememberServerContent records the server's version of content. An empty
// content (export unavailable) records nothing.
func rememberServerContent(ctx context.Context, p privateStateWriter, serverContent string) diag.Diagnostics {
	if serverContent == "" {
		return nil
	}
	raw, err := json.Marshal(hashServerContent(serverContent))
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError("Encode private state", err.Error())
		return diags
	}
	return p.SetKey(ctx, serverContentKey, raw)
}

// keepConfiguredContent returns the configured content when the server's
// content is a normalised form of it that this provider already saw, and the
// server's content otherwise.
func keepConfiguredContent(ctx context.Context, p privateStateReader, configured types.String, serverContent types.String) (types.String, diag.Diagnostics) {
	if configured.IsNull() || configured.IsUnknown() || serverContent.IsNull() || serverContent.IsUnknown() {
		return serverContent, nil
	}
	if configured.ValueString() == serverContent.ValueString() {
		return serverContent, nil
	}
	raw, diags := p.GetKey(ctx, serverContentKey)
	if diags.HasError() || len(raw) == 0 {
		return serverContent, diags
	}
	var recorded string
	if err := json.Unmarshal(raw, &recorded); err != nil {
		return serverContent, diags
	}
	if recorded == hashServerContent(serverContent.ValueString()) {
		return configured, diags
	}
	return serverContent, diags
}
