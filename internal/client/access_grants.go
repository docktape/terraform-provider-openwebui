package client

import (
	"context"
	"net/http"
	"sort"
)

// accessGrant is the Open WebUI wire representation of a single access grant.
type accessGrant struct {
	ID            string `json:"id,omitempty"`
	PrincipalType string `json:"principal_type"`
	PrincipalID   string `json:"principal_id"`
	Permission    string `json:"permission"`
}

// accessControlToGrants converts the provider's nested access_control map
// ({"read"|"write": {"group_ids": [...], "user_ids": [...]}}) into the flat
// access_grants list the Open WebUI API expects. A nil map yields an
// empty list (owner-only / private).
func accessControlToGrants(ac map[string]any) []accessGrant {
	grants := []accessGrant{}
	if ac == nil {
		return grants
	}
	for _, permission := range []string{"read", "write"} {
		section, ok := ac[permission].(map[string]any)
		if !ok {
			continue
		}
		for _, id := range anyToStrings(section["group_ids"]) {
			grants = append(grants, accessGrant{PrincipalType: "group", PrincipalID: id, Permission: permission})
		}
		for _, id := range anyToStrings(section["user_ids"]) {
			grants = append(grants, accessGrant{PrincipalType: "user", PrincipalID: id, Permission: permission})
		}
	}
	return grants
}

// grantsToAccessControl converts an access_grants list back into the provider's
// nested access_control map. Wildcard ("*") principals are skipped because the
// provider models access strictly by concrete group/user IDs. Returns nil when
// there are no concrete grants.
func grantsToAccessControl(grants []accessGrant) map[string]any {
	read := map[string]any{"group_ids": []string{}, "user_ids": []string{}}
	write := map[string]any{"group_ids": []string{}, "user_ids": []string{}}
	sections := map[string]map[string]any{"read": read, "write": write}

	found := false
	for _, g := range grants {
		if g.PrincipalID == "" || g.PrincipalID == "*" {
			continue
		}
		section, ok := sections[g.Permission]
		if !ok {
			continue
		}
		var key string
		switch g.PrincipalType {
		case "group":
			key = "group_ids"
		case "user":
			key = "user_ids"
		default:
			continue
		}
		cur, _ := section[key].([]string)
		section[key] = append(cur, g.PrincipalID)
		found = true
	}
	if !found {
		return nil
	}
	return map[string]any{"read": read, "write": write}
}

func anyToStrings(value any) []string {
	switch v := value.(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

// accessControlKeys flattens an access_control map into a sorted list of
// "permission:principal_type:principal_id" keys so two maps can be compared as
// sets, ignoring ordering and nil-versus-empty differences.
func accessControlKeys(ac map[string]any) []string {
	grants := accessControlToGrants(ac)
	keys := make([]string, 0, len(grants))
	for _, g := range grants {
		keys = append(keys, g.Permission+":"+g.PrincipalType+":"+g.PrincipalID)
	}
	sort.Strings(keys)
	return keys
}

// accessControlEqual reports whether two access_control maps describe the same
// set of concrete (group/user) grants.
func accessControlEqual(a, b map[string]any) bool {
	ka, kb := accessControlKeys(a), accessControlKeys(b)
	if len(ka) != len(kb) {
		return false
	}
	for i := range ka {
		if ka[i] != kb[i] {
			return false
		}
	}
	return true
}

// syncAccessGrants makes the server's grants match desired after an update.
//
// Since Open WebUI v0.14 the resource update endpoints (tools, models, skills,
// knowledge, prompts) ignore access_grants in the request body; grants can only
// be changed through the dedicated <resource>/access/update endpoint. Older
// versions honour grants on update, so the update response already matches and
// no extra request is made. When the response differs, desired is sent to path
// (extra fields such as the model id are merged into the body) and the decoded
// response is written to out. It returns true when out was populated.
func (c *Client) syncAccessGrants(ctx context.Context, path string, extra map[string]any, desired, actual map[string]any, out any) (bool, error) {
	if accessControlEqual(desired, actual) {
		return false, nil
	}
	body := map[string]any{"access_grants": accessControlToGrants(desired)}
	for k, v := range extra {
		body[k] = v
	}
	if err := c.do(ctx, http.MethodPost, path, nil, body, out); err != nil {
		return false, err
	}
	return true, nil
}
