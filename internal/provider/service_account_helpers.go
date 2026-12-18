package provider

import (
	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var serviceAccountAttrSpec = []AttrSpec{
	initialGrantsAttrSpec,
	{TFName: "team_id", JSONName: "teamId", Kind: Scalar},
	{TFName: "name", JSONName: "name", Kind: Scalar},
	{TFName: "description", JSONName: "description", Kind: Scalar},
	{TFName: "icon", JSONName: "icon", Kind: Scalar},
	{TFName: "role", JSONName: "role", Kind: Scalar},
	{TFName: "disabled", JSONName: "disabled", Kind: Scalar, OmitOnNull: true},
	{TFName: "labels", JSONName: "labels", Kind: Set, OmitOnNull: true, Children: []AttrSpec{{TFName: "key", JSONName: "key", Kind: Scalar}, {TFName: "value", JSONName: "value", Kind: Scalar}}},
	{TFName: "on_behalf_of", JSONName: "onBehalfOf", Kind: AtomicObject, Children: []AttrSpec{
		{TFName: "user_id", JSONName: "userId", Kind: Scalar},
		{TFName: "agent_ids", JSONName: "agentIds", Kind: Set},
	}},
}

var onBehalfOfAttrTypes = map[string]attr.Type{
	"user_id":   types.StringType,
	"agent_ids": types.SetType{ElemType: types.StringType},
}

func (r *ServiceAccountResource) AttrSpecs() []AttrSpec { return serviceAccountAttrSpec }
func (r *ServiceAccountResource) APIShape() any         { return client.GetServiceAccountResponse{} }

// Tokens have their own resource; creator and organization metadata are authentication-owned.
func (r *ServiceAccountResource) KnownIntentionallySkipped() []string {
	return []string{"tokens", "organizationId"}
}
