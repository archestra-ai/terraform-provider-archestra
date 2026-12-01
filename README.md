# Archestra Provider


The provider has **37 Terraform resources and six Terraform data sources**. Every resource is generated as a Crossplane managed resource in both the cluster and namespaced scopes. Relationships, team bindings, sharing and organization defaults are configured on their parent resource. Retired resource names have no aliases; the [migration guide](MIGRATION-v3.md) maps each one to its replacement.

[![Crossplane mappings](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/archestra-ai/terraform-provider-archestra/main/.github/badges/crossplane-coverage.json)](.github/workflows/crossplane-coverage.yml)

Source for two artifacts, both regenerated from a single Terraform
schema and shipped together on every `vX.Y.Z` tag:

- `archestra-ai/archestra` on the [Terraform Registry](https://registry.terraform.io/providers/archestra-ai/archestra/latest)
- `xpkg.upbound.io/archestra/provider-archestra` on [Upbound Marketplace](https://marketplace.upbound.io/providers/archestra/provider-archestra)

End users install from those. This README walks a new contributor
through extending the provider.

API versions are independent of provider versions. See [API compatibility](COMPATIBILITY.md) for the required API capability floor and the tested release.

Release evidence (native acceptance, both-scope Crossplane reconciliation and package checks) is recorded in [the audit](audit/README.md).

## Resource coverage

The implemented surface follows product objects and Settings. Configuration and
sharing live with their owner. See the generated [resource reference](docs/resources)
and [data sources](docs/data-sources) for exact fields, examples and import formats.

| Terraform | Crossplane group / kind |
|---|---|
| `archestra_agent` | `agent` / `Agent` |
| `archestra_agent_runtime_tiers` | `agent` / `RuntimeTiers` |
| `archestra_api_key` | `credential` / `APIKey` |
| `archestra_auto_router` | `llm` / `AutoRouter` |
| `archestra_blob_provider` | `storage` / `BlobProvider` |
| `archestra_chatops_ms_teams` | `chatops` / `MSTeams` |
| `archestra_chatops_slack` | `chatops` / `Slack` |
| `archestra_chatops_slack_agent_bot` | `chatops` / `SlackAgentBot` |
| `archestra_chatops_telegram` | `chatops` / `Telegram` |
| `archestra_cost_export` | `llm` / `CostExport` |
| `archestra_credential` | `credential` / `Credential` |
| `archestra_environment` | `environment` / `Environment` |
| `archestra_github_app` | `credential` / `GitHubApp` |
| `archestra_github_pat` | `credential` / `GitHubPAT` |
| `archestra_guardrails_policy` | `security` / `GuardrailsPolicy` |
| `archestra_identity_provider` | `identity` / `Provider` |
| `archestra_knowledge_base` | `knowledge` / `KnowledgeBase` |
| `archestra_knowledge_connector` | `knowledge` / `Connector` |
| `archestra_knowledge_directory` | `knowledge` / `Directory` |
| `archestra_knowledge_file` | `knowledge` / `File` |
| `archestra_limit` | `limit` / `Limit` |
| `archestra_mcp_gateway` | `gateway` / `Gateway` |
| `archestra_mcp_registry_entry` | `mcp` / `RegistryEntry` |
| `archestra_mcp_runtime_tiers` | `mcp` / `RuntimeTiers` |
| `archestra_mcp_server` | `mcp` / `Server` |
| `archestra_model` | `llm` / `Model` |
| `archestra_model_pool` | `llm` / `ModelPool` |
| `archestra_model_provider` | `llm` / `ModelProvider` |
| `archestra_oauth_client` | `credential` / `OAuthClient` |
| `archestra_oauth_client_federated_credential` | `credential` / `OAuthClientFederatedCredential` |
| `archestra_openappa_battery_install` | `security` / `BatteryInstall` |
| `archestra_organization_settings` | `organization` / `Settings` |
| `archestra_plugin` | `plugin` / `Plugin` |
| `archestra_project` | `project` / `Project` |
| `archestra_project_file` | `project` / `File` |
| `archestra_remote_agent` | `a2a` / `RemoteAgent` |
| `archestra_role` | `identity` / `Role` |
| `archestra_schedule` | `schedule` / `Schedule` |
| `archestra_service_account` | `identity` / `ServiceAccount` |
| `archestra_service_account_api_key` | `credential` / `ServiceAccountAPIKey` |
| `archestra_service_account_federated_credential` | `identity` / `ServiceAccountFederatedCredential` |
| `archestra_share_link` | `marketplace` / `ShareLink` |
| `archestra_site_notification` | `organization` / `SiteNotification` |
| `archestra_skill` | `skill` / `Skill` |
| `archestra_team` | `team` / `Team` |
| `archestra_virtual_key` | `llm` / `VirtualKey` |

The data sources are `archestra_agent`, `archestra_tool`,
`archestra_mcp_tool_calls`, `archestra_blob_provider` and `archestra_auto_router`
(both looked up by name), and the lookups that find an object made outside
Terraform so configuration needs no pasted ID: `archestra_team` (by ID or
name), `archestra_user` (by email), `archestra_service_account`,
`archestra_environment`, `archestra_mcp_server`, `archestra_model`,
`archestra_model_provider`, `archestra_role`, `archestra_project`,
`archestra_knowledge_base`, `archestra_oauth_client`,
`archestra_mcp_registry_entry`, `archestra_skill` (all by name) and
`archestra_identity_provider` (by provider ID). Tool lookup accepts an optional MCP server filter;
agent lookup includes its relationships. Data sources read existing state.

Crossplane resources use `<group>.archestra.crossplane.io` in cluster scope and
`<group>.archestra.m.crossplane.io` in namespaced scope, serving `v1alpha1`.
See [the audit](audit/README.md) for executed evidence and each frozen binary's
boundary. Generated types are schema coverage, not proof of reconciliation.

## 1. Build it

```bash
git clone https://github.com/archestra-ai/terraform-provider-archestra
cd terraform-provider-archestra
make install   # compiles + installs to $GOPATH/bin
```

## 2. Point Terraform at your local build

Create `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    "archestra-ai/archestra" = "/path/to/your/$GOPATH/bin"
  }
  direct {}
}
```

Now any `terraform apply` resolves `archestra-ai/archestra` to your
local binary instead of the published Registry version.

## 3. Smoke-test against a local Archestra

```bash
export ARCHESTRA_BASE_URL=http://localhost:9000
export ARCHESTRA_API_KEY=arch_...      # mint via Settings → API Keys
cd examples/basic && terraform apply
```

If this works, your dev_overrides wiring is right. If it doesn't,
fix that before touching any code.

## 4. Add or modify a Terraform resource

Each resource lives in `internal/provider/resource_<name>.go` and is
registered in `provider.go`'s `Resources()` function. The loop:

1. Implement the resource (or change the existing one) + register it.
2. Add an example under `examples/resources/archestra_<name>/`.
3. Add an acceptance test (`resource_<name>_test.go`) — every bug fix needs a regression test too.
4. `make generate` — refreshes `docs/` from your example via tfplugindocs.
5. `make test && make testacc` — unit + drift checks, then acceptance against `$ARCHESTRA_BASE_URL`.

Architecture (merge-patch + AttrSpec, the two drift-check tests)
and the full new-resource checklist are in
[`ARCHITECTURE.md`](ARCHITECTURE.md) and
[`CONTRIBUTING.md`](CONTRIBUTING.md). Read them before touching the
schema — skipping leads to phantom plan diffs and silent backend drift.

## 5. Expose it as a Crossplane Managed Resource (optional)

A Managed Resource (**MR**) is the Kubernetes object a Crossplane
provider reconciles to backend state — `kubectl apply` a YAML, the
controller calls the Archestra API. To pick up a `—` row in the
coverage table above:

### a. Wire the config

1. Whitelist the TF resource name in `crossplane/config/external_name.go`.
2. Add a configurator block in **both** `crossplane/config/cluster/<group>/config.go` and `.../namespaced/<group>/config.go` setting `r.ShortGroup` (becomes `<group>.archestra.crossplane.io`) and `r.Kind` (CamelCase singular).
3. `make -C crossplane generate` — runs upjet over the TF schema (using the binary built in step 1) and produces the Go types, controllers, and CRDs for your new MR.

### b. Try it locally

Prereq: a local k8s cluster with Crossplane installed (OrbStack /
kind / minikube — the controller runs **out of cluster** against
whichever `kubectl` context you're pointing at, so you don't need
to package and install an xpkg).

```bash
# in repo root, rebuild the TF binary if you've changed the schema
go build -o terraform-provider-archestra .

cd crossplane
make generate
make build                                   # _output/bin/<host>/provider

# 1. Apply the CRDs so your cluster knows about the new Kind
kubectl apply -f package/crds/

# 2. ProviderConfig + creds pointing at your local Archestra
kubectl create secret generic archestra-creds -n crossplane-system \
  --from-literal=credentials='{"api_key":"arch_...","base_url":"http://localhost:9000"}'

cat <<EOF | kubectl apply -f -
apiVersion: archestra.crossplane.io/v1beta1
kind: ProviderConfig
metadata: { name: default }
spec:
  credentials:
    source: Secret
    secretRef: { namespace: crossplane-system, name: archestra-creds, key: credentials }
EOF

# 3. Run the controller (foreground, against $KUBECONFIG's current context)
./_output/bin/$(go env GOOS)_$(go env GOARCH)/provider --debug

# 4. In another shell: apply your MR YAML and watch it reconcile
kubectl apply -f examples/cluster/<group>/<kind>.yaml
kubectl get <kind>.<group>.archestra.crossplane.io -w
```

`make e2e` (kind + uptest), the namespaced (v2) scope wiring, and
the upjet config reference live in
[`crossplane/README.md`](crossplane/README.md).

## 6. Ship it

Open a PR with a conventional-commit title (`feat:`, `fix:`, etc.).
After it merges:

```
commit on main
        │
        ▼
release-please opens "chore(main): release vX.Y.Z"
        │  merge
        ▼
tag vX.Y.Z  ──▶  build-release (no secrets)
                   goreleaser --skip=publish,sign: zips, manifest, SHA256SUMS
                   Crossplane package from those zips + Marketplace assets
                     ──▶  ghcr.io/archestra-ai/ci/provider-archestra (staging)
                     │
                     ▼
                 attest-release (archestra-ai/.github attest-provenance.yml,
                   a job no build step runs in): attest every file and the package digest
                     │
                     ▼
                 publish-release (archestra-ai/.github release-publish.yml):
                   hand the request to archestra-ai/release-publisher; the run ends
                     │
                     ▼
                 release-publisher (after an Engineering approval):
                   verifies, signs SHA256SUMS with the registry key,
                   copies the package to xpkg.upbound.io/archestra
                     │
                     ▼
                 release-finalize.yml (started by Release Gate, or its
                 half-hourly sweep, once the publisher run succeeded):
                   checks the publication, uploads the signed files to the
                   draft release, then publishes it ──▶  GitHub release ──▶  Terraform Registry
                     │
                     ▼
                 verify-marketplace: public listing, digest and logo
```

This repository holds no signing key or registry token: the GPG key and the
Upbound robot token live only in the publisher. A stable release waits in the
publisher's `stable-release` environment for an Engineering member who did not
merge or start it, for up to 30 days; the Release Please run does not wait for
it. When the publisher run succeeds, **Release Finalize** checks it, uploads the
signed files and publishes the release. Retry a failed publication with **Re-run
failed jobs** on the Release Please run: it sends a new request (a new approval)
without attesting again, and the publisher is idempotent. A failed finalize is
retried by its sweep, or by **Run workflow** on **Release Finalize** with the
`<run id>-<attempt>` of the Release Please run. To prove the path without a release, run **Release
Please** on `main` with `publisher_smoke`: it signs and uploads to a draft
release and writes no tag or package. Repository visibility is managed by the
Upbound organization owner.
A publication failure does not roll back earlier publication steps.

Release Please creates the release as a draft, with its tag. `upload-release`
publishes it after its last asset: the repository has immutable releases, so a
published release takes no more assets, and the Terraform Registry only sees a
release that has every file.

See [the audit](audit/README.md) for the release evidence.
