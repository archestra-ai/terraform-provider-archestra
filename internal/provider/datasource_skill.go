package provider

import (
	"context"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

func NewSkillDataSource() datasource.DataSource {
	return &namedLookupDataSource{spec: namedLookupSpec{
		typeName:    "skill",
		noun:        "Skill",
		description: "Finds a skill by its exact name among the skills these credentials can see, such as one synced from a repository outside Terraform. Its `id` is the `skill_id` of a `native` reference in an agent's `skills`.",
		key:         namedLookupField{tf: "name", json: "name", desc: "Exact name of the skill."},
		fields: []namedLookupField{
			{tf: "description", json: "description", desc: "Skill description."},
			{tf: "scope", json: "scope", desc: "Who the skill is shared with: `personal`, `team` or `org`."},
			{tf: "source_type", json: "sourceType", desc: "Where the skill's content comes from, such as a repository it is synced from."},
		},
		list: func(ctx context.Context, c *client.ClientWithResponses, name string) ([]map[string]any, error) {
			// The lookup needs no manifest bodies.
			includeContent := false
			return listAllPages(func(limit, offset int) (int, []byte, error) {
				r, err := c.GetSkillsWithResponse(ctx, &client.GetSkillsParams{Search: &name, IncludeContent: &includeContent, Limit: &limit, Offset: &offset})
				if err != nil {
					return 0, nil, err
				}
				return r.StatusCode(), r.Body, nil
			})
		},
	}}
}
